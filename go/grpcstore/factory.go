// Package grpcstore wires store-grpc-go into store-gateway's optional gRPC
// factory. It is a separate module so gateway consumers that do not enable
// gRPC do not download gRPC dependencies.
package grpcstore

import (
	"context"
	"fmt"

	gostore "github.com/coenddt/go-store"
	storegrpc "github.com/coenddt/store-grpc-go"
	storegateway "github.com/coenddt/store-gateway-go"
)

// Factory starts a store-grpc-go server.
type Factory struct {
	Options storegrpc.Options
}

// Handle adapts *storegrpc.Server to the gateway lifecycle.
type Handle struct {
	server *storegrpc.Server
	port   int
}

// Start implements storegateway.GRPCFactory.
func (f Factory) Start(_ context.Context, st any, host string, port int) (storegateway.GRPCHandle, error) {
	store, ok := st.(*gostore.Store)
	if !ok {
		return nil, fmt.Errorf("DEPENDENCY_MISSING:grpcstore 需要 *gostore.Store，实际 %T", st)
	}
	server, err := storegrpc.NewServer(store, f.Options)
	if err != nil {
		return nil, err
	}
	if err := server.Serve(storegrpc.ServerOptions{Host: host, Port: port}); err != nil {
		return nil, err
	}
	return &Handle{server: server, port: port}, nil
}

// Port returns the configured port. Port 0 is not used by gateway defaults;
// tests using an ephemeral port should read the address from the gRPC server.
func (h *Handle) Port() int { return h.port }

// Close implements io.Closer.
func (h *Handle) Close() error {
	h.server.Shutdown()
	return nil
}
