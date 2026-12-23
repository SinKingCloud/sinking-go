# 路由和中间件

[返回文档库](../README.md) · [Sinking-Web 首页](README.md) · [下一篇 · 参数绑定和响应](requests.md)

本页请求可以直接发给[运行中的示例](README.md)。独立代码片段沿用首页的导入别名 `web` 和引擎变量 `r`，放在服务启动前执行。

## 选路由

| 注册方式 | 请求 | 读取结果 |
| --- | --- | --- |
| `r.GET("/health", handler)` | `GET /health` | 固定路径 |
| `r.GET("/books/:id", handler)` | `GET /books/42` | `c.Param("id")` 返回 `"42"` |
| `r.GET("/books/:id/chapters/:no", handler)` | `GET /books/42/chapters/3` | `id` 是 `"42"`，`no` 是 `"3"` |
| `r.GET("/files/*path", handler)` | `GET /files/go/http/main.go` | `c.Param("path")` 返回 `"go/http/main.go"` |
| `r.ANY("/status", handler)` | `POST /status` | 共用一个处理器 |

引擎按 HTTP 方法分别建树，提供 `GET`、`POST`、`PUT`、`DELETE`、`PATCH`、`HEAD`、`OPTIONS`、`TRACE`。`ANY` 会依次注册这八种方法。单独注册 `GET` 时，需要为有需求的 `HEAD` 或预检 `OPTIONS` 请求另写路由。

路径注册和匹配有四处容易混淆。

- `:id` 只匹配一段。固定路径优先，例如同时注册 `/books/latest` 和 `/books/:id` 时，请求 `/books/latest` 命中固定路径。
- `*path` 匹配剩余的一段或多段，放在模式末尾。需要响应 `/files` 时额外注册 `/files`。同一层出现多个动态规则时，匹配顺序受注册顺序影响。
- 路由解析忽略空路径段，例如 `/books/42` 和 `/books/42/` 命中相同模式。引擎在匹配前还会清理重复斜杠和点路径段。
- 同一方法、同一路径重复注册会替换原处理函数。方法与路径的组合没有命中时走 `NotFound`。

下面的两个请求分别返回路径和 404，第二个请求缺少 `*path` 对应的内容。

```sh
curl -sS http://127.0.0.1:18080/api/v1/paths/reference/go/routing
# {"path":"reference/go/routing"}

curl -sS http://127.0.0.1:18080/api/v1/paths/
# {"code":404,"message":"404 Not Found"}
```

需要排查注册结果时，可以在所有路由注册完成后打印 `r.Routes()`。返回的每个 `RouteInfo` 包含 `Method`、`Pattern`、`Handler`。遍历顺序可能变化，生成稳定清单时请自行排序。

```go
for _, route := range r.Routes() {
    log.Printf("%s %s", route.Method, route.Pattern)
}
```

## 分组和嵌套

`Group` 直接拼接父组和子组前缀。各段用 `/` 开头，组名末尾省略 `/`，便于读出完整路径。

```go
api := r.Group("/api")
v1 := api.Group("/v1")
v1.GET("/books/:id", func(c *web.Context) {
    c.String(200, "book %s", c.Param("id"))
})
v2 := api.Group("/v2")
v2.GET("/books/:id", func(c *web.Context) {
    c.JSON(200, web.H{"id": c.Param("id")})
})
```

同样的书号，`GET /api/v1/books/42` 会得到 `book 42`，`GET /api/v2/books/42` 会得到 `{"id":"42"}`。这些是独立片段，仓库自带示例只注册了 `/api/v1`。

**组中间件按路径字符串前缀生效。** `Group("/api")` 的中间件也会覆盖 `/api2`，甚至覆盖该前缀下没有匹配路由的请求。需要分隔相近的路径时，可以用 `c.Path == "/api" || strings.HasPrefix(c.Path, "/api/")` 明确判断边界。引擎按组创建顺序收集中间件，同组内按 `Use` 的传入顺序执行。

## 在处理器前后执行逻辑

下面的片段给一组请求附加语言值，缺少可接受的语言时直接返回 400。把它放到首页最小程序的 `r.Run` 前，可访问 `/catalog/title?lang=en` 和 `/catalog/title?lang=fr` 验证两个分支。

```go
catalog := r.Group("/catalog")
catalog.Use(func(c *web.Context) {
    lang := c.DefaultQuery("lang", "zh")
    if lang != "zh" && lang != "en" {
        c.JSON(400, web.H{"message": "只支持 zh 和 en"})
        c.Abort()
        return
    }
    c.Set("lang", lang)
    c.Next()
    log.Printf("最终状态码 %d", c.StatusCode)
})
catalog.GET("/title", func(c *web.Context) {
    c.JSON(200, web.H{"lang": c.GetString("lang")})
})
```

| 调用 | 行为 |
| --- | --- |
| `c.Next()` | 立即进入其余处理函数，完成后回到当前函数继续执行 |
| `c.Abort()` | 跳过还没进入的处理函数，当前函数仍会执行后面的语句，通常紧接 `return` |
| `c.IsAborted()` | 检查是否调用过 `Abort`，可在外层中间件的 `Next` 之后判断 |
| `c.Fail(code, message)` | 终止后续执行并写错误响应，当前函数也要及时 `return`。它与 `Abort` 设置的索引不同，不能依赖 `IsAborted` 判断所有失败 |
| 只有 `return` | 当前中间件返回后，外层循环还会调用下一个处理函数，不能用它单独拦截请求 |

### 传递同一请求的数据

`c.Set` 存入的值只属于当前请求。`value, ok := c.Get("lang")` 可区分键不存在和键存在但内容为空。类型明确时可用下表中的快捷方法，这些方法在类型不匹配时返回对应零值。

| 数据类型 | 读取方法 |
| --- | --- |
| 字符串、布尔值 | `GetString`、`GetBool` |
| 数字 | `GetInt`、`GetInt64`、`GetUint`、`GetUint64`、`GetFloat64` |
| 时间、时长 | `GetTime`、`GetDuration` |
| 字符串切片 | `GetStringSlice` |
| `map[string]interface{}`、`map[string]string`、`map[string][]string` | `GetStringMap`、`GetStringMapString`、`GetStringMapStringSlice` |

例如 `c.Set("id", int64(42))` 对应 `c.GetInt64("id")`，`GetInt` 不会帮你转换数字。请求结束前提取异步工作需要的值，避免后台任务继续写入已经结束的 HTTP 响应。

## 日志、异常和错误响应

`web.New()` 创建空引擎。`web.Default()` 创建时注册 `Recovery()`，初始调试模式关闭。之后调用 `SetDebugMode(true)` 会改变异常信息和启动输出，访问日志需通过 `Use` 显式注册。

```go
r := web.New()
r.Use(web.Logger(), web.Recovery())
r.SetDebugMode(false)
r.SetErrorHandle(&web.ErrorHandel{
    NotFound: func(c *web.Context) {
        c.JSON(404, web.H{"error": "没有这个接口"})
    },
    Fail: func(c *web.Context, code int, message string) {
        c.JSON(code, web.H{"error": message})
    },
})
r.GET("/check", func(c *web.Context) {
    if c.Query("name") == "" {
        c.Fail(400, "缺少 name")
        return
    }
    c.String(200, "OK")
})
```

- 类型名是 `ErrorHandel`，注册方法是 `SetErrorHandle`。即使从路由组调用，也会设置整个引擎的回调。
- `Logger` 放在 `Recovery` 前面，可以在异常被处理后记录状态。它记录完整的 `RequestURI`，应避免把敏感信息放进查询串。直接向 `c.Writer` 写入内容的处理器可能让 `c.StatusCode` 保持为 0。
- `Recovery` 捕获同一请求调用栈的 panic。默认响应为 500 和 `Internal Server Error`，调试模式会附带堆栈。业务层只想包裹一个同步调用时，可使用 `web.Try(func() { ... }, func(value interface{}) { ... })`，自行处理捕获值。

## 限流

示例在 `/quota` 组外创建一个共享的 `web.NewLimitRate(2, 2)`，每个请求执行 `limiter.Check(1)`。同一秒内前两次返回 200，随后返回 429。跨过秒边界会恢复额度。

```sh
for i in 1 2 3 4
do
  curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18080/quota/ping
done
```

`Check(1)` 返回 `true` 表示触发限流。`Wait(1)` 则阻塞到有额度时返回，它每隔 500 毫秒检查一次，无法通过请求上下文取消。每次请求选择一种方式即可。

当前实现按 Unix 秒重置容量，`NewLimitRate(limit, rate)` 的第二个参数不会让额度在一秒内平滑恢复。建议使用相同的正数并按次消耗 1。`GetLimitRateIns("catalog", 20)` 可按固定键复用实例，同一键以后仍使用第一次的配置。实例保存在当前进程内，键没有自动淘汰机制，应控制键的数量。不同服务实例各自计数。

源码可查 [引擎与分组](../../sinking-web/sinking.go)、[匹配树](../../sinking-web/trie.go)、[处理顺序](../../sinking-web/context.go)、[错误恢复](../../sinking-web/recovery.go) 和 [限流实现](../../sinking-web/limit_rate.go)。
