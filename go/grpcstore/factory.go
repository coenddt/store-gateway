// Package grpcstore wires store-grpc-go into store-gateway's optional gRPC
// factory. It is a separate module so gateway consumers that do not enable
// gRPC do not download gRPC dependencies.
package grpcstore

import (
	"context"
	"fmt"
	"net"
	"strconv"

	gostore "github.com/coenddt/go-store"
	storegateway "github.com/coenddt/store-gateway-go"
	storegrpc "github.com/coenddt/store-grpc-go"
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

// Port returns the actual bound port, including when Start requested port 0.
func (h *Handle) Port() int {
	if h == nil || h.server == nil {
		return 0
	}
	_, rawPort, err := net.SplitHostPort(h.server.Addr())
	if err != nil {
		return h.port
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return h.port
	}
	return port
}

// Close implements io.Closer.
func (h *Handle) Close() error {
	h.server.Shutdown()
	return nil
}
