package storegateway

import (
	"context"
	"io"
)

// GRPCHandle is the lifecycle returned by an optional gRPC carrier.
type GRPCHandle interface {
	io.Closer
	Port() int
}

// GRPCFactory starts a gRPC server for the host store. Implementations may wrap
// store-grpc-go; gateway intentionally does not import grpc directly.
type GRPCFactory interface {
	Start(ctx context.Context, st interface{}, host string, port int) (GRPCHandle, error)
}

// RestoreFunc adapts a host definition-restore function.
type RestoreFunc func(ctx context.Context, tenant, env string) error

// RestoreDefs implements RestoreDefs with a function.
func (f RestoreFunc) RestoreDefs(tenant, env string) error {
	return f(context.Background(), tenant, env)
}
