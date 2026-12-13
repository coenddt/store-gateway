package storegateway

import (
	"fmt"
	"net/http"

	gostore "github.com/coenddt/go-store"
	storeapi "github.com/coenddt/store-api-go"
	storegraphql "github.com/coenddt/store-graphql/go"
)

// HTTPConfig is the shared REST/GraphQL listener.
type HTTPConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// RESTConfig enables and passes through REST options.
type RESTConfig struct {
	Enabled bool `json:"enabled"`
	storeapi.Options
}

// GraphQLConfig enables and passes through GraphQL options. Path is owned by
// the gateway and is not interpreted by the GraphQL adapter.
type GraphQLConfig struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
	storegraphql.Options
}

// GRPCConfig describes the independent gRPC listener. A factory is required
// when Enabled is true; this keeps gateway's core module free of a mandatory
// gRPC dependency and makes missing optional carriers explicit.
type GRPCConfig struct {
	Enabled bool        `json:"enabled"`
	Host    string      `json:"host"`
	Port    int         `json:"port"`
	Factory GRPCFactory `json:"-"`
}

// ReloadConfig enables definition restoration before reassembly.
type ReloadConfig struct {
	Tenant   string      `json:"tenant"`
	Env      string      `json:"env"`
	Restorer RestoreDefs `json:"-"`
}

// RestoreDefs is implemented by hosts with persistent definition restore.
type RestoreDefs interface {
	RestoreDefs(tenant, env string) error
}

// Options is the complete gateway configuration.
type Options struct {
	HTTP    HTTPConfig    `json:"http"`
	REST    RESTConfig    `json:"rest"`
	GraphQL GraphQLConfig `json:"graphql"`
	GRPC    GRPCConfig    `json:"grpc"`
	Reload  *ReloadConfig `json:"reload"`
	Mounts  []Mount       `json:"-"`
}

// Mount is an extension seam invoked after REST/GraphQL assembly and on each
// reload. Implementations register routes on the supplied mux.
type Mount func(mux *http.ServeMux, ctx MountContext) error

// MountContext is passed to each extension mount.
type MountContext struct {
	Store *gostore.Store
}

func readSkins(opts Options) error {
	if !opts.REST.Enabled && !opts.GraphQL.Enabled && !opts.GRPC.Enabled && len(opts.Mounts) == 0 {
		return fmt.Errorf("ERR_NO_SKIN:rest / graphql / grpc 至少启用一项，或提供 mounts")
	}
	if opts.Reload != nil && (opts.Reload.Tenant == "" || opts.Reload.Env == "") {
		return fmt.Errorf("ERR_RELOAD_CONFIG:opts.reload 须提供 tenant 与 env（进程级单 ns）")
	}
	if opts.GRPC.Enabled && opts.GRPC.Factory == nil {
		return fmt.Errorf("DEPENDENCY_MISSING:启用 gRPC 需注入 GRPC.Factory（import store-grpc-go/cmd 适配或自定义实现）")
	}
	return nil
}

// DefaultOptions returns the conventional fixed ports for file/config-file
// deployments. Programmatic Options may leave ports at 0 to request an
// ephemeral port from the operating system; Serve preserves that value.
func DefaultOptions() Options {
	return Options{
		HTTP: HTTPConfig{Host: "127.0.0.1", Port: 3000},
		GRPC: GRPCConfig{Host: "127.0.0.1", Port: 50051},
	}
}

func applyDefaults(opts Options) Options {
	if opts.HTTP.Host == "" {
		opts.HTTP.Host = "127.0.0.1"
	}
	if opts.GraphQL.Path == "" {
		opts.GraphQL.Path = "/graphql"
	}
	if opts.GRPC.Host == "" {
		opts.GRPC.Host = "127.0.0.1"
	}
	return opts
}
