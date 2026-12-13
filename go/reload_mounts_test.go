package storegateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	gostore "github.com/coenddt/go-store"
)

func TestReloadRebuildsMountsAndKeepsOldHandlerOnAssemblyFailure(t *testing.T) {
	st, err := gostore.Open("sqlite::memory:")
	if err != nil {
		t.Skipf("[环境依赖] FFI unavailable: %v", err)
	}
	defer st.Close()
	version := "v1"
	failMount := false
	mount := func(mux *http.ServeMux, _ MountContext) error {
		if failMount {
			return errors.New("mount boom")
		}
		mux.HandleFunc("/-/version", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(version))
		})
		return nil
	}
	gateway, err := Serve(st, Options{Mounts: []Mount{mount}})
	if err != nil {
		t.Fatal(err)
	}
	defer gateway.Close(context.Background())
	getVersion := func() string {
		request := httptest.NewRequest(http.MethodGet, "/-/version", nil)
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, request)
		return response.Body.String()
	}
	if got := getVersion(); got != "v1" {
		t.Fatalf("before reload = %q", got)
	}
	version = "v2"
	if _, err := gateway.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := getVersion(); got != "v2" {
		t.Fatalf("after reload = %q", got)
	}
	failMount = true
	if _, err := gateway.Reload(context.Background()); err == nil {
		t.Fatal("invalid reassembly must fail")
	}
	if got := getVersion(); got != "v2" {
		t.Fatalf("failed reload replaced old handler: %q", got)
	}
}
