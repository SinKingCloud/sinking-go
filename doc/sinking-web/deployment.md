# 运行服务和转发请求

[返回文档库](../README.md) · [Sinking-Web 首页](README.md) · [文件和模板](files.md) · [WebSocket 回显服务](../sinking-websocket/quickstart.md)

## 选择启动方式

| 需求 | 做法 |
| --- | --- |
| 本机开发 | `r.Run("127.0.0.1:8080")` |
| 已准备证书和私钥，在 Go 中终止 TLS | `r.RunTLS("127.0.0.1:8443", "cert.pem", "key.pem")` |
| 单独设置请求头读取时间、复用现有监听器、处理停机信号 | 用 `http.Server{Handler: r}` |

`Run` 和 `RunTLS` 都会阻塞并返回启动或运行错误。默认读、写超时各为 60 秒。在启动前可以通过引擎方法配置。

```go
r := web.Default()
r.SetTimeOut(10*time.Second, 30*time.Second)
r.GET("/", func(c *web.Context) {
    c.String(200, "OK")
})
if err := r.Run("127.0.0.1:8080"); err != nil {
    log.Fatal(err)
}
```

`SetTimeOut` 的第一个参数用于 `ReadTimeout`、`ReadHeaderTimeout` 和 `IdleTimeout`，第二个参数用于 `WriteTimeout`。`RunTLS` 使用相同设置。监听地址写作 `127.0.0.1:8080` 时只有本机可达，写作 `:8080` 时监听所有可用接口。

## 接入标准库服务器和平滑停机

`Engine` 实现了 `ServeHTTP`。下面这段代码接收已注册路由的 `r`，超时由创建的 `http.Server` 控制。

```go
server := &http.Server{
    Addr:              "127.0.0.1:8080",
    Handler:           r,
    ReadHeaderTimeout: 5 * time.Second,
    ReadTimeout:       15 * time.Second,
    WriteTimeout:      30 * time.Second,
    IdleTimeout:       time.Minute,
}
if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
    log.Fatal(err)
}
```

需要接入服务管理器时，参照 [main.go 的 serve 函数](examples/main.go)。它用 `signal.NotifyContext` 监听 `Ctrl+C` 和 `SIGTERM`，在另一个 goroutine 启动 HTTP 服务，并单独处理监听失败。收到退出信号后，主流程给 `Shutdown` 5 秒等待请求结束，超时再调用 `Close`。

WebSocket 升级后由应用接管连接，`Shutdown` 不会替你断开已接管的连接。需要长期维持连接时，应由业务记录并关闭这些连接。可参考 [Sinking-Admin 的 HTTP 生命周期](../../sinking-admin/server/app/http/route/server.go) 和 [Socket 服务](../../sinking-admin/server/app/service/socket/)。

## 在本机运行 HTTP 反向代理

从仓库根目录打开终端 A。这个独立程序监听 `18081`，HTTP 上游由 `httptest.NewServer` 在随机回环端口启动。只试 HTTP 时不需要启动其他服务。

```sh
cd doc/sinking-web/examples
go run ./proxy
```

在终端 B 发送两个请求。

```sh
curl -sS 'http://127.0.0.1:18081/origin/books?page=2'
# GET /books?page=2

curl -sS --data 'name=Go' http://127.0.0.1:18081/origin/orders
# POST /orders
```

返回的文本是上游实际收到的方法和地址。[代理代码](examples/proxy/main.go) 去掉 `/origin` 前缀，保留了查询串。`PROXY` 会注册与 `ANY` 相同的八种方法。

```go
r.PROXY("/origin/*path", upstream.URL, nil,
    func(req *http.Request, _ http.ResponseWriter, _ *httputil.ReverseProxy) {
        req.URL.Path = strings.TrimPrefix(req.URL.Path, "/origin")
        req.URL.RawPath = ""
    },
    func(w http.ResponseWriter, _ *http.Request, _ error) {
        http.Error(w, "上游暂不可用", http.StatusBadGateway)
    },
)
```

这里第三个参数是可选的 `*log.Logger`，第四个参数在转发前执行，第五个参数处理 HTTP 代理的上游错误。过滤函数没有返回值。需要提前拒绝请求时，可在组中间件或普通处理器中做检查。

## 通过同一个代理连接 WebSocket

保留终端 A 的代理服务。这里额外使用 [Sinking-WebSocket 示例](../sinking-websocket/quickstart.md)，建议使用 Go 1.22 及以上版本。终端 B、C 分别从仓库根目录执行。

终端 B 启动 WebSocket 上游。

```sh
cd doc/sinking-websocket/examples
go run ./echo
```

终端 C 运行客户端，连接代理的 `/events` 路由。

```sh
cd doc/sinking-websocket/examples
go run ./client -url ws://127.0.0.1:18081/events -send 'hello'
```

预期打印 `hello` 并退出。数据经过三个位置。

```text
Go 客户端 → ws://127.0.0.1:18081/events → ws://127.0.0.1:18082/ws
```

代理使用 `c.WebSocketProxy` 连接 `ws://127.0.0.1:18082/ws`，回调里将转发请求的 `Host` 设置为原始访问地址，以便回显服务处理浏览器的同源校验。普通 `curl` 访问 `/events` 时，示例会主动返回 400 和 `请使用 WebSocket 客户端`。验证完毕，在两个服务终端分别按 `Ctrl+C` 退出。

## 四个代理入口如何选择

| 方法 | 适用场景 | 回调和返回值 |
| --- | --- | --- |
| `r.PROXY(pattern, uri, logger, filter, errorHandle)` | 固定路由转发到固定地址 | 自动选择 HTTP 或 WebSocket，返回 `*RouterGroup`，内部忽略代理方法返回的错误 |
| `c.HttpProxy(uri, logger, filter, errorHandle)` | 在某个 HTTP 处理器里决定是否转发 | `filter` 可操作 `*httputil.ReverseProxy`，方法返回 `error` |
| `c.WebSocketProxy(uri, logger, filter, errorHandle)` | 在连接升级前做业务判断 | `filter` 接受 `*http.Request` 和 `http.ResponseWriter`，方法返回 `error` |
| `c.Proxy(uri, logger, filter, errorHandle)` | 同一个处理器根据已配置的目标协议转发 | 与 HTTP 代理回调签名一致，WebSocket 分支的第三个回调参数为 `nil`，方法返回 `error` |

只想转发 GET 时，可在普通 GET 处理器里调用代理方法。此处的 `upstream.URL` 对应上面示例中由 `httptest.NewServer` 返回的地址。

```go
r.GET("/reports/*path", func(c *web.Context) {
    if err := c.HttpProxy(upstream.URL, nil, nil, nil); err != nil {
        log.Print(err)
    }
})
```

### 转发行为和常见问题

- HTTP 分支默认保留请求路径，目标带基础路径时由 `httputil.NewSingleHostReverseProxy` 拼接。需要移除公开前缀时，在过滤函数里同时处理 `Path` 与 `RawPath`。
- WebSocket 目标需写清协议、主机、端口和路径。该分支使用目标路径建立上游连接。响应对象需支持 `http.Hijacker`，自定义包装器需保留相应能力。连接接管后不能再对原 `ResponseWriter` 写普通 JSON 响应。
- HTTP 代理的部分错误直接交给 `errorHandle` 或默认反向代理处理。WebSocket 拨号失败等情况应检查方法的返回值。需要获取返回错误时，请使用 `Context` 上的代理方法。
- 引擎的写超时也用于上游拨号等阶段。WebSocket 建连成功后清除连接截止时间，长连接的心跳由上游业务处理。
- [当前代理实现](../../sinking-web/util.go) 中，HTTPS 和 WSS 上游连接都设置了 `InsecureSkipVerify: true`。文档示例仅连接本机测试服务。需要校验远端证书的场景，应选用启用了证书校验的代理传输，并将上游地址限定在服务端配置的范围内。

[回到指南首页](README.md) · [查看代理源码](../../sinking-web/util.go) · [查看示例程序](examples/proxy/main.go)
