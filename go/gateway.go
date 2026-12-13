package storegateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	gostore "github.com/coenddt/go-store"
	storeapi "github.com/coenddt/store-api-go"
	storegraphql "github.com/coenddt/store-graphql/go"
)

// Gateway owns the current HTTP handler and optional gRPC lifecycle.
type Gateway struct {
	store    *gostore.Store
	opts     Options
	server   *http.Server
	listener net.Listener
	grpc     GRPCHandle

	mu       sync.RWMutex
	handler  http.Handler
	reloadMu sync.Mutex
}

// Serve validates config, builds the first handler, starts HTTP and optional
// gRPC, then returns after the socket is listening.
func Serve(st *gostore.Store, opts Options) (*Gateway, error) {
	if st == nil {
		return nil, fmt.Errorf("ERR_NO_STORE:gateway 需要已初始化的 *gostore.Store")
	}
	if err := readSkins(opts); err != nil {
		return nil, err
	}
	opts = applyDefaults(opts)
	handler, _, err := assembleHTTP(st, opts)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", opts.HTTP.Host, opts.HTTP.Port))
	if err != nil {
		return nil, err
	}
	g := &Gateway{store: st, opts: opts, handler: handler, listener: listener}
	if opts.GRPC.Enabled {
		handle, err := opts.GRPC.Factory.Start(context.Background(), st, opts.GRPC.Host, opts.GRPC.Port)
		if err != nil {
			_ = listener.Close()
			return nil, err
		}
		g.grpc = handle
	}
	g.server = &http.Server{Handler: g, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = g.server.Serve(listener) }()
	return g, nil
}

func assembleHTTP(st *gostore.Store, opts Options) (http.Handler, int, error) {
	mux := http.NewServeMux()
	if opts.REST.Enabled {
		restOpts := opts.REST.Options
		if err := storeapi.New(mux, st, restOpts); err != nil {
			return nil, 0, err
		}
	}
	if opts.GraphQL.Enabled {
		gqlOpts := opts.GraphQL.Options
		if gqlOpts.Schemas == nil {
			names, err := st.ListSchemas()
			if err != nil {
				return nil, 0, err
			}
			gqlOpts.Schemas = make([]map[string]any, 0, len(names))
			for _, name := range names {
				defn, err := st.SchemaDefinition(name)
				if err != nil {
					return nil, 0, fmt.Errorf("读取 schema %s 失败: %w", name, err)
				}
				gqlOpts.Schemas = append(gqlOpts.Schemas, defn)
			}
		}
		schema, err := storegraphql.Build(st, gqlOpts)
		if err != nil {
			return nil, 0, err
		}
		mux.Handle(opts.GraphQL.Path, storegraphql.Handler(schema, gqlOpts))
	}
	ctx := MountContext{Store: st}
	for i, mount := range opts.Mounts {
		if mount == nil {
			return nil, 0, fmt.Errorf("ERR_BAD_MOUNT:mounts[%d] 须为函数", i)
		}
		if err := mount(mux, ctx); err != nil {
			return nil, 0, err
		}
	}
	names, err := st.ListSchemas()
	if err != nil {
		return nil, 0, err
	}
	resources := activeResources(names)
	return mux, len(resources), nil
}

func activeResources(names []string) []string {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		if len(name) > 7 && name[len(name)-7:] == "Deleted" {
			base := name[:len(name)-7]
			if _, ok := set[base]; ok {
				continue
			}
		}
		out = append(out, name)
	}
	return out
}

// ServeHTTP atomically delegates to the current assembled snapshot.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && r.URL.Path == "/-/reload" {
		g.handleReload(w)
		return
	}
	g.mu.RLock()
	handler := g.handler
	g.mu.RUnlock()
	handler.ServeHTTP(w, r)
}

func (g *Gateway) handleReload(w http.ResponseWriter) {
	resources, err := g.Reload(context.Background())
	if err != nil {
		writeReloadError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"reloaded": true, "resources": resources}})
}

// Reload serializes reassembly. Definition restore and full construction finish
// before the old handler is swapped, so failures preserve the previous routes.
func (g *Gateway) Reload(ctx context.Context) (int, error) {
	g.reloadMu.Lock()
	defer g.reloadMu.Unlock()
	if g.opts.Reload != nil {
		restorer := g.opts.Reload.Restorer
		if restorer == nil {
			restorer, _ = g.storeAsRestorer()
		}
		if restorer == nil {
			return 0, fmt.Errorf("ERR_RELOAD_UNSUPPORTED:opts.reload 已配置，但未注入 Restorer 且 store 未提供 RestoreDefs")
		}
		if err := restorer.RestoreDefs(g.opts.Reload.Tenant, g.opts.Reload.Env); err != nil {
			return 0, err
		}
	}
	handler, resources, err := assembleHTTP(g.store, g.opts)
	if err != nil {
		return 0, err
	}
	g.mu.Lock()
	g.handler = handler
	g.mu.Unlock()
	return resources, nil
}

func (g *Gateway) storeAsRestorer() (RestoreDefs, bool) {
	restorer, ok := any(g.store).(RestoreDefs)
	return restorer, ok
}

// GRPC returns the active optional gRPC handle.
func (g *Gateway) GRPC() GRPCHandle { return g.grpc }

// Addr returns the actual HTTP listener address.
func (g *Gateway) Addr() string { return g.listener.Addr().String() }

// URL returns the local HTTP base URL.
func (g *Gateway) URL() string { return "http://" + g.Addr() }

// Close stops HTTP and the optional gRPC server.
func (g *Gateway) Close(ctx context.Context) error {
	err := g.server.Shutdown(ctx)
	if g.grpc != nil {
		if closeErr := g.grpc.Close(); err == nil {
			err = closeErr
		}
	}
	return err
}

func writeReloadError(w http.ResponseWriter, err error) {
	code := "ERR_RELOAD_FAILED"
	if len(err.Error()) >= 20 && err.Error()[:20] == "ERR_RELOAD_UNSUPPORTED" {
		code = "ERR_RELOAD_UNSUPPORTED"
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]any{"code": code, "message": err.Error()}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
