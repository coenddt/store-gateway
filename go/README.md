# store-gateway-go

REST + GraphQL 共享 HTTP、可选 gRPC、扩展 mounts 与原子 reload 的 Go 组合器。

## 使用

```go
g, err := storegateway.Serve(st, storegateway.Options{
    HTTP: storegateway.HTTPConfig{Host: "127.0.0.1", Port: 3000},
    REST: storegateway.RESTConfig{Enabled: true, Options: storeapi.Options{Prefix: "/api"}},
    GraphQL: storegateway.GraphQLConfig{Enabled: true, Path: "/graphql", Options: gqlOpts},
    Mounts: []storegateway.Mount{
        func(mux *http.ServeMux, ctx storegateway.MountContext) error {
            return storeendpoint.Mount(mux, endpointOpts)
        },
    },
})
defer g.Close(context.Background())
```

启用 gRPC 时单独引入 `github.com/coenddt/store-gateway-go/grpcstore`（子 module），避免 HTTP-only 使用者引入 gRPC：

```go
GRPC: storegateway.GRPCConfig{
    Enabled: true, Host: "127.0.0.1", Port: 50051,
    Factory: grpcstore.Factory{Options: grpcOpts},
}
```

## reload

`POST /-/reload` 或 `Gateway.Reload(ctx)` 在互斥锁内先执行可选 `RestoreDefs(tenant, env)`，再完整构建新 mux；只有构建成功才原子替换。失败保留旧 handler 并返回 500。配置了 `Reload` 但宿主未实现 `RestoreDefs` 时返回 `ERR_RELOAD_UNSUPPORTED`，不会假装已恢复定义。

## 已验证与边界

- `ERR_NO_SKIN`、`ERR_RELOAD_CONFIG`、gRPC `DEPENDENCY_MISSING` 均为构造期硬错误；mount-only 合法。
- 真实 go-store + REST + GraphQL 共享端口测试通过；reload 成功换代、失败保留旧路由、unsupported 500 均有测试。
- gRPC 子模块已完成编译接线；真实端口 CRUD 由 `store-grpc-go` 自身测试覆盖，网关侧尚未增加启动级测试（待补）。
- Go 宿主当前没有 `RestoreDefs`，因此配置 `Reload` 的端到端恢复仍需宿主能力或测试 fake；本库只断言缺失时显式失败。
- 与 Node 不同，Go 的 GraphQL 构建需要 `Options.Schemas` 提供定义（go-store 不回读 defn），网关不发明跨进程定义缓存。
- 未实现 Node 的旧 Fastify app 异步关闭语义；Go 每次 reload 创建新 `ServeMux`，旧 handler 无独立资源句柄，等待在途请求由共享 `http.Server` 生命周期管理。
