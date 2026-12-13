// Command store-gateway runs the REST/GraphQL gateway on SQLite. gRPC requires
// a host composition with the grpcstore factory and is rejected when enabled.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	gostore "github.com/coenddt/go-store"
	"github.com/coenddt/go-store/metadef"
	storegateway "github.com/coenddt/store-gateway-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("STORE_SQLITE_DSN")
	if dsn == "" {
		return fmt.Errorf("ERR_GATEWAY_CONFIG: STORE_SQLITE_DSN 必填")
	}
	if library := os.Getenv("RUST_STORE_FFI"); library != "" {
		gostore.LibraryPath = library
	}
	store, err := gostore.Open(dsn)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := metadef.EnsureSchemaAndWorkflowBuiltins(store); err != nil {
		return err
	}
	schemas, err := metadef.NewService(store, metadef.KindSchema, nil)
	if err != nil {
		return err
	}
	workflows, err := metadef.NewWorkflowService(store, nil)
	if err != nil {
		return err
	}
	tenant, env := os.Getenv("META_TENANT"), os.Getenv("META_ENV")
	opts := storegateway.DefaultOptions()
	opts.HTTP.Port = envInt("STORE_HTTP_PORT", 3000)
	opts.REST.Enabled = envBool("STORE_REST_ENABLED", true)
	opts.GraphQL.Enabled = envBool("STORE_GRAPHQL_ENABLED", true)
	if tenant != "" || env != "" {
		if tenant == "" || env == "" {
			return fmt.Errorf("ERR_RELOAD_CONFIG: META_TENANT 与 META_ENV 必须同时提供")
		}
		opts.Reload = &storegateway.ReloadConfig{
			Tenant: tenant, Env: env,
			Restorer: storegateway.NewCombinedRestorer(schemas, workflows),
		}
		if err := opts.Reload.Restorer.RestoreDefs(tenant, env); err != nil {
			return fmt.Errorf("启动恢复定义失败: %w", err)
		}
	}
	gateway, err := storegateway.Serve(store, opts)
	if err != nil {
		return err
	}
	log.Printf("store-gateway listening on %s", gateway.Addr())
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return gateway.Close(ctx)
}

func envInt(name string, fallback int) int {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		log.Fatalf("%s 非法: %v", name, err)
	}
	return value
}

func envBool(name string, fallback bool) bool {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		log.Fatalf("%s 非法: %v", name, err)
	}
	return value
}
