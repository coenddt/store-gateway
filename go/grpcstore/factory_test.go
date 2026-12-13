package grpcstore

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"

	gostore "github.com/coenddt/go-store"
	storegateway "github.com/coenddt/store-gateway-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestGatewayStartsRealGRPCEphemeralPort(t *testing.T) {
	st, err := gostore.Open("sqlite::memory:")
	if err != nil {
		t.Skipf("[环境依赖] FFI unavailable: %v", err)
	}
	defer st.Close()
	if err := st.Register(map[string]any{"name": "GatewayItem", "idPrefix": "gi", "fields": map[string]any{"name": "string"}}); err != nil {
		t.Fatal(err)
	}
	factory := Factory{}
	gateway, err := storegateway.Serve(st, storegateway.Options{
		REST: storegateway.RESTConfig{Enabled: false},
		GRPC: storegateway.GRPCConfig{Enabled: true, Port: 0, Factory: factory},
		Mounts: []storegateway.Mount{func(mux *http.ServeMux, _ storegateway.MountContext) error {
			mux.HandleFunc("/-/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
			return nil
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gateway.Close(context.Background())
	handle := gateway.GRPC()
	if handle == nil || handle.Port() == 0 {
		t.Fatalf("actual gRPC port not exposed: %+v", handle)
	}
	conn, err := grpc.DialContext(context.Background(), net.JoinHostPort("127.0.0.1", strconv.Itoa(handle.Port())),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}
