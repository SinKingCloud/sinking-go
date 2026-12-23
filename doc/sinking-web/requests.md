# 参数绑定和响应

[返回文档库](../README.md) · [Sinking-Web 首页](README.md) · [路由和中间件](routing.md) · [下一篇 · 文件和模板](files.md)

先按首页运行示例。本页使用 [books.go](examples/books.go) 中的接口，既可以快速读取一个值，也可以把多个字段绑定到结构体。

## 按参数来源选择方法

| 数据来源 | 只读一个值 | 带默认值 | 读全部 | 结构体绑定 |
| --- | --- | --- | --- | --- |
| 路径 `/books/:id` | `c.Param("id")` | `c.DefaultParam("id", "0")` | `c.AllParam()` | `c.BindParam(&dst)` |
| URL 查询串 `?page=2` | `c.Query("page")` | `c.DefaultQuery("page", "1")` | `c.AllQuery()` | `c.BindQuery(&dst)` |
| URL 编码表单 | `c.Form("name")` | `c.DefaultForm("name", "访客")` | `c.AllForm()` | `c.BindForm(&dst)` |
| JSON 请求体 | 解码到对应字段 | 先初始化目标结构体 | `c.Body()` | `c.BindJson(&dst)` |
| 上传表单 | `c.FormFile("file")` | — | `c.MultipartForm()` | [按字段处理文件](files.md) |

`DefaultParam` 在键不存在时使用默认值。`DefaultQuery` 和 `DefaultForm` 在值为空字符串时也使用默认值。`AllQuery` 与 `AllForm` 每个键只保留第一个值。

`Form` 直接使用 `http.Request.FormValue`，也可能读到 URL 上的参数。只接收请求体表单时用 `AllForm` 或 `BindForm`，它们调用 `ParseForm` 并读取 `PostForm`。处理 `multipart/form-data` 时先用 `MultipartForm` 解析，普通文本字段位于返回值的 `Value` 中。

## 同时读取路径、查询串和请求头

```sh
curl -i -H 'X-Request-ID: sample-42' \
  'http://127.0.0.1:18080/api/v1/books/42?lang=en'
```

响应头中会有 `X-Request-Id: sample-42`，正文为 `{"id":42,"lang":"en","request_id":"sample-42"}`。这里的编号由 `BindParam` 读入整数，语言由 `DefaultQuery` 读取，请求编号由组中间件放入 `Context`。删掉请求头和查询串后，语言回退到 `zh`，请求编号回退到 `local`。

更底层的 HTTP 信息通过标准库对象读取。以下是可放进处理器的片段。

```go
agent := c.Request.Header.Get("User-Agent")
tags := c.Request.URL.Query()["tag"]
c.JSON(200, web.H{"agent": agent, "tags": tags, "ip": c.ClientIP(false)})
```

请求 `?tag=go&tag=web` 时，`tags` 是 `["go","web"]`。`c.ClientIP(false)` 从 `RemoteAddr` 分离主机地址。`c.ClientIP(true)` 依次取 `X-Forwarded-For` 首项和 `X-Real-Ip`，都没有时返回空串。仅在上游代理已核实并覆盖这些头时采用代理模式。

## 查询参数和表单绑定

```sh
curl -sS http://127.0.0.1:18080/api/v1/books
# {"page":1,"size":20}

curl -sS 'http://127.0.0.1:18080/api/v1/books?page=2&size=5'
# {"page":2,"size":5}

curl -sS 'http://127.0.0.1:18080/api/v1/books?page=x'
# {"code":400,"message":"page 必须为正整数，size 范围为 1 到 100"}

curl -sS --data 'name=Sam&subscribe=true' http://127.0.0.1:18080/api/v1/form
# {"name":"Sam","subscribe":true}
```

分页接口的关键逻辑如下所示。

```go
var query struct {
    Page int `json:"page" default:"1"`
    Size int `json:"size" default:"20"`
}
if err := c.BindQuery(&query); err != nil || query.Page < 1 || query.Size < 1 || query.Size > 100 {
    c.Fail(400, "page 必须为正整数，size 范围为 1 到 100")
    return
}
c.JSON(200, query)
```

使用 `BindQuery`、`BindForm` 和 `BindParam` 时，记住下面四点。

1. 传入非空结构体指针，字段必须可以导出。三种方法都按 `json` 标签查找键，没有标签时按 Go 字段名查找。标签会被整体使用，写作 `json:"page"`，避免在这类输入结构体上附加 `,omitempty`。
2. 普通数字、字符串和布尔字段在输入为空时，优先保留已有的非零值，否则尝试 `default`。例如新建的分页结构体在省略 `size` 时得到 20。
3. 指针字段能表达“没有提交”与“主动提交零值”的差异。例如 `Enabled *bool` 且标签为 `json:"enabled"` 时，未提供该键可得到 `nil`，明确传 `false` 会得到指向 `false` 的指针。
4. 单个字段转换失败通常会被跳过。上例中 `page=x` 留下零值，返回 400 的是业务层范围检查。需要区分“缺失”“格式错误”和“合法零值”时，可以取 `c.Request.URL.Query()` 中的原值，用 `strconv.Atoi` 等方法单独解析。

### 支持的字段类型

| 类型 | 传入的值 | 说明 |
| --- | --- | --- |
| `string`、各宽度整数、浮点数、`bool` | `name=Go`、`count=12`、`rate=1.5`、`open=true` | 整数按十进制解析，布尔值按 `strconv.ParseBool` 解析 |
| `time.Duration` | `timeout=250ms` | 支持 `time.ParseDuration` 接受的格式 |
| `time.Time` | `date=2026-01-02` | 搭配 `time_format:"2006-01-02"`。默认格式为 RFC3339，也支持 `unix` 和 `unixnano` |
| 结构体、map | `filter={"lang":"zh"}` | 用 JSON 解码字段值，放入 URL 时要编码，例如 `curl -G --data-urlencode 'filter={"lang":"zh"}'` |
| 切片、重复项 | `tag=go&tag=web` | 直接从 `c.Request.URL.Query()["tag"]` 或已解析的表单中读取多值 |

无时区的日期默认使用本地时区。可通过 `time_utc:"true"` 使用 UTC，或通过 `time_location:"Asia/Shanghai"` 指定已安装的时区。两者同时设置时，`time_location` 优先。以上时间标签用于路径、查询串和表单绑定。

## JSON 与原始请求体

```sh
curl -sS -H 'Content-Type: application/json' \
  -d '{"title":"Go","pages":180}' http://127.0.0.1:18080/api/v1/preview
# {"title":"Go","pages":180}

curl -sS -H 'Content-Type: application/json' \
  -d '{"title":"Go","pages":0}' http://127.0.0.1:18080/api/v1/preview
# {"code":400,"message":"书名不能为空，页数必须为正整数"}
```

`BindJson` 的大小写与源码一致。它用 `c.Body()` 读取完整请求体，再用 `encoding/json.Unmarshal` 解码。语法或字段类型错误会返回 `error`，缺少必填字段、空标题等业务错误仍由处理器检查。JSON 不会自动应用前面介绍的 `default` 标签。

`c.Body()` 读取成功后重新设置可读的请求体，适合在解码前查看小文本。读取失败时它返回空字符串。示例在读取前通过 `http.MaxBytesReader` 限制请求体为 64 KiB。要区分读取失败和空内容，可自行用 `io.ReadAll` 处理原始请求体并检查错误。

### 多来源绑定的顺序

`BindAll(&dst)` 依次尝试路径、查询串、表单、JSON，后面成功绑定的同名字段可能覆盖先前的值。各步骤的错误会被忽略。需要明确错误原因时逐个调用 `BindParam`、`BindQuery` 或 `BindJson`。例如修改某本书时，可从路径单独取得书号，让 JSON 结构体只包含允许修改的标题和页数。

## 写响应

| 调用 | 结果 |
| --- | --- |
| `c.String(200, "共 %d 本", count)` | 格式化文本，使用 `fmt.Sprintf` 规则 |
| `c.JSON(200, web.H{"ok": true})` | 编码 JSON，末尾带换行 |
| `c.SetHeader("Content-Type", "application/octet-stream")` 配合 `c.Data(200, data)` | 自定义类型并输出 `[]byte` |
| `c.SetStatus(204)` | 写入状态码，不添加正文 |
| `c.Redirect(302, "/welcome")` | 设置 `Location` 并写入状态码 |
| `c.Fail(400, "参数错误")` | 输出错误并停止后续处理，详见[错误处理](routing.md) |
| `c.HTML(200, "welcome.tmpl", data)` | 使用已加载的[模板](files.md)渲染页面 |

先 `SetHeader`，再调用写入状态或正文的方法。`SetStatus` 会立即调用 `WriteHeader`，响应开始后不能再替换状态码。直接使用 `c.Writer` 输出时，框架的 `c.StatusCode` 不会自动更新。

源码可查 [参数绑定](../../sinking-web/bind.go)、[标签常量](../../sinking-web/constant.go)、[上下文](../../sinking-web/context.go) 和 [客户端地址](../../sinking-web/util.go)。
