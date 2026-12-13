package storegateway

import (
	"context"
	"testing"

	gostore "github.com/coenddt/go-store"
	metadef "github.com/coenddt/go-store/metadef"
)

func TestReloadRestoresPersistedSchemaThroughInjectedService(t *testing.T) {
	st, err := gostore.Open("sqlite::memory:")
	if err != nil {
		t.Skipf("[环境依赖] FFI unavailable: %v", err)
	}
	defer st.Close()
	if err := metadef.EnsureBuiltins(st, metadef.KindSchema); err != nil {
		t.Fatal(err)
	}
	svc, err := metadef.NewService(st, metadef.KindSchema, nil)
	if err != nil {
		t.Fatal(err)
	}
	defn := map[string]any{
		"name": "ReloadItem", "collection": "ReloadItem", "idPrefix": "ri",
		"fields": map[string]any{"name": map[string]any{"type": "string"}},
	}
	if _, err := svc.Persist(context.Background(), defn, metadef.Options{Tenant: "t1", Env: "test"}); err != nil {
		t.Fatal(err)
	}
	g := &Gateway{
		store: st,
		opts: Options{
			REST:   RESTConfig{Enabled: true, Options: storeAPIOptions("/api")},
			Reload: &ReloadConfig{Tenant: "t1", Env: "test", Restorer: svc},
		},
	}
	if _, err := g.Reload(context.Background()); err != nil {
		t.Fatalf("reload restore: %v", err)
	}
	if _, err := st.SchemaDefinition("ReloadItem"); err != nil {
		t.Fatalf("persisted definition was not registered: %v", err)
	}
}
