package storegateway

import (
	"context"
	"testing"

	gostore "github.com/coenddt/go-store"
	"github.com/coenddt/go-store/metadef"
)

func TestGatewayGraphQLUsesRegisteredDefinitionsOnReload(t *testing.T) {
	st, err := gostore.Open("sqlite::memory:")
	if err != nil {
		t.Skipf("[环境依赖] FFI unavailable: %v", err)
	}
	defer st.Close()
	if err := metadef.EnsureSchemaAndWorkflowBuiltins(st); err != nil {
		t.Fatal(err)
	}
	svc, err := metadef.NewService(st, metadef.KindSchema, st.Register)
	if err != nil {
		t.Fatal(err)
	}
	defn := map[string]any{
		"name": "LiveReloadItem", "collection": "live_reload_item",
		"fields": map[string]any{"name": map[string]any{"type": "string"}},
	}
	if _, err := svc.Persist(context.Background(), defn, metadef.Options{Tenant: "t1", Env: "test"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.RestoreDefs("t1", "test"); err != nil {
		t.Fatal(err)
	}
	opts := DefaultOptions()
	opts.HTTP.Port = 0
	opts.REST = RESTConfig{Enabled: true, Options: storeAPIOptions("/api")}
	opts.GraphQL.Enabled = true
	opts.Reload = &ReloadConfig{Tenant: "t1", Env: "test", Restorer: svc}
	g, err := Serve(st, opts)
	if err != nil {
		t.Fatalf("initial assemble must read registered defs: %v", err)
	}
	defer g.Close(context.Background())

	defn["fields"].(map[string]any)["added"] = map[string]any{"type": "string"}
	if _, err := svc.Persist(context.Background(), defn, metadef.Options{Tenant: "t1", Env: "test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Reload(context.Background()); err != nil {
		t.Fatalf("reload with registered defs: %v", err)
	}
}
