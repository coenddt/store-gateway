package storegateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	gostore "github.com/coenddt/go-store"
)

func TestReadSkinsAndReloadConfig(t *testing.T) {
	if err := readSkins(Options{}); err == nil || !strings.Contains(err.Error(), "ERR_NO_SKIN") {
		t.Fatalf("empty skins = %v", err)
	}
	if err := readSkins(Options{Mounts: []Mount{func(*http.ServeMux, MountContext) error { return nil }}}); err != nil {
		t.Fatalf("mount-only rejected: %v", err)
	}
	if err := readSkins(Options{REST: RESTConfig{Enabled: true}, Reload: &ReloadConfig{Tenant: "t"}}); err == nil || !strings.Contains(err.Error(), "ERR_RELOAD_CONFIG") {
		t.Fatalf("reload config = %v", err)
	}
	if err := readSkins(Options{GRPC: GRPCConfig{Enabled: true}}); err == nil || !strings.Contains(err.Error(), "DEPENDENCY_MISSING") {
		t.Fatalf("grpc missing = %v", err)
	}
}

func TestAssembleMountsAndAtomicReloadFailure(t *testing.T) {
	st := openGatewayStore(t)
	var generation atomic.Int32
	mount := func(mux *http.ServeMux, _ MountContext) error {
		n := generation.Add(1)
		mux.HandleFunc("/-/generation", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(string(rune('0' + n))))
		})
		return nil
	}
	g, err := Serve(st, Options{HTTP: HTTPConfig{Port: 0}, Mounts: []Mount{mount}})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close(context.Background())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/-/generation", nil)
	g.ServeHTTP(rec, req)
	if rec.Body.String() != "1" {
		t.Fatalf("initial generation = %q", rec.Body.String())
	}
	resources, err := g.Reload(context.Background())
	if err != nil || resources < 1 {
		t.Fatalf("reload resources=%d err=%v", resources, err)
	}
	rec = httptest.NewRecorder()
	g.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/-/generation", nil))
	if rec.Body.String() != "2" {
		t.Fatalf("reload generation = %q", rec.Body.String())
	}

	// A failing mount must not replace the working snapshot.
	g.opts.Mounts = append(g.opts.Mounts, func(*http.ServeMux, MountContext) error { return errors.New("mount boom") })
	if _, err := g.Reload(context.Background()); err == nil {
		t.Fatal("failing reload succeeded")
	}
	rec = httptest.NewRecorder()
	g.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/-/generation", nil))
	if rec.Body.String() != "2" {
		t.Fatalf("failed reload replaced old handler: %q", rec.Body.String())
	}
}

func TestReloadUnsupportedAndHTTPEndpoint(t *testing.T) {
	st := openGatewayStore(t)
	g, err := Serve(st, Options{
		HTTP:   HTTPConfig{Port: 0},
		Reload: &ReloadConfig{Tenant: "t1", Env: "dev"},
		Mounts: []Mount{func(*http.ServeMux, MountContext) error { return nil }},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close(context.Background())
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/-/reload", nil))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "ERR_RELOAD_UNSUPPORTED") {
		t.Fatalf("reload %d %s", rec.Code, rec.Body.String())
	}
}

func TestRealRESTAndGraphQL(t *testing.T) {
	st := openGatewayStore(t)
	g, err := Serve(st, Options{
		HTTP:    HTTPConfig{Port: 0},
		REST:    RESTConfig{Enabled: true, Options: storeAPIOptions("/api")},
		GraphQL: GraphQLConfig{Enabled: true, Path: "/graphql", Options: graphqlOptions()},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close(context.Background())
	response, err := http.Get(g.URL() + "/api/User")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("REST status = %d", response.StatusCode)
	}
	response, err = http.Get(g.URL() + "/graphql")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("GraphQL GET status = %d", response.StatusCode)
	}
}

func openGatewayStore(t *testing.T) *gostore.Store {
	t.Helper()
	st, err := gostore.Open(t.TempDir() + "/gateway.db")
	if err != nil {
		t.Skipf("[环境依赖] 需要 rust_store_ffi: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	defn := testUserDefn()
	if err := st.Register(defn); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureTables(defn); err != nil {
		t.Fatal(err)
	}
	return st
}
