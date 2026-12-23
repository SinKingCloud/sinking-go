# Sinking-Web 使用指南

[返回文档库](../README.md) · [项目介绍](../../sinking-web/README.md) · [完整示例](examples/)

Sinking-Web 用 Go 标准库把一次 HTTP 请求交给一组处理函数。`Engine` 负责匹配方法和路径，`RouterGroup` 让同一业务的接口共用路径前缀和中间件，`Context` 负责读取请求、传递数据和写响应。可以单独启动服务，也可以把引擎作为 `http.Handler` 交给已有的服务器。

## 按任务查阅

| 想做什么 | 查看哪里 | 可以运行的示例 |
| --- | --- | --- |
| 第一次发请求、在自己的项目中接入 | 本页 | [服务入口](examples/main.go) |
| 分组、路径参数、拦截请求、自定义错误、限流 | [路由和中间件](routing.md) | `/api/v1/paths/*path`、`/quota/ping` |
| 分页、JSON、表单、时间参数、请求头和响应 | [参数绑定和响应](requests.md) | [图书接口](examples/books.go) |
| 单文件和多文件上传、下载、静态目录、模板 | [文件和模板](files.md) | [文件接口](examples/files.go)、[页面模板](examples/views/welcome.tmpl) |
| HTTP、HTTPS、自定义服务器、平滑停机、反向代理 | [运行服务和转发请求](deployment.md) | [代理入口](examples/proxy/main.go) |

## 先运行仓库里的示例

准备 Go 和 `curl`。示例模块声明 Go 1.20，本文用 Go 1.27.4 验证。框架源码使用了 `io.ReadAll` 等较新的标准库 API，使用现代 Go 工具链可以避免旧版本编译失败。示例只在本机运行，无需数据库、Redis 或第三方服务。

在仓库根目录打开终端 A 并执行以下命令。示例模块通过 [go.mod](examples/go.mod) 中的 `replace` 直接使用仓库里的框架代码。

```sh
cd doc/sinking-web/examples
go run .
```

看到 `监听 127.0.0.1:18080` 后，在终端 B 依次执行以下三个请求。

```sh
curl -sS http://127.0.0.1:18080/health

curl -sS -H 'X-Request-ID: sample-42' \
  'http://127.0.0.1:18080/api/v1/books/42?lang=en'

curl -sS -H 'Content-Type: application/json' \
  -d '{"title":"Go","pages":180}' \
  http://127.0.0.1:18080/api/v1/preview
```

预期依次得到三行 JSON。

```text
{"ok":true}
{"id":42,"lang":"en","request_id":"sample-42"}
{"title":"Go","pages":180}
```

第二个请求同时演示了路径参数、查询参数和中间件传值。第三个请求只预览提交内容，服务不会保存书籍。JSON 对象的字段顺序不影响结果。终端 A 按 `Ctrl+C` 停止服务。端口占用时可执行 `go run . -addr 127.0.0.1:19080`，并把请求中的端口一起改为 `19080`。

## 在自己的 Go 项目里接入

从一个空的工作目录开始。若已有 Go 模块，只需在模块目录执行最后一条安装命令。

```sh
mkdir hello-web
cd hello-web
go mod init example.com/hello-web
go get github.com/SinKingCloud/sinking-go/sinking-web
```

模块默认包名是 `sinking_web`。本文统一用 `web` 作导入别名。将下面的完整程序保存为 `main.go`。

```go
package main

import (
    "log"
    "net/http"

    web "github.com/SinKingCloud/sinking-go/sinking-web"
)

func main() {
    r := web.Default()
    r.GET("/hello/:name", func(c *web.Context) {
        c.JSON(http.StatusOK, web.H{"hello": c.Param("name")})
    })
    if err := r.Run("127.0.0.1:8080"); err != nil {
        log.Fatal(err)
    }
}
```

执行 `go run .`，在另一个终端访问 `curl -sS http://127.0.0.1:8080/hello/Go`，应返回 `{"hello":"Go"}`。`web.H` 是 `map[string]interface{}` 的简写，结构体也能直接传给 `c.JSON`。

想核对当前分支的行为时，可用本地模块替换。从仓库根目录执行以下命令，再把上面的 `main.go` 放入新建的临时目录并运行 `go run .`。

```sh
repo=$(pwd)
cd "$(mktemp -d)"
go mod init example.com/hello-local
go mod edit -replace="github.com/SinKingCloud/sinking-go/sinking-web=$repo/sinking-web"
go mod edit -require=github.com/SinKingCloud/sinking-go/sinking-web@v0.0.0
```

## 常见问题

| 现象 | 首先检查 |
| --- | --- |
| 提示找不到 `go.mod` | 在示例模块目录执行 `go run .`，仓库根目录下有多个独立模块 |
| 启动提示找不到 `views/*.tmpl` | 从 `doc/sinking-web/examples` 启动，模板与静态文件按进程工作目录解析 |
| 同一个地址，浏览器能打开，提交表单却返回 404 | 检查处理器注册的 HTTP 方法和完整路径，可用 [Routes](routing.md) 查看 |
| 绑定后整数一直是 0 | 检查字段是否导出、`json` 标签是否匹配和输入能否解析为整数，见[参数绑定](requests.md) |
| 修改了文件上传的内存额度，仍收到 413 | 核对独立的请求体上限，见[文件和模板](files.md) |

## 从示例读到业务项目

1. 从 [路由注册](../../sinking-web/sinking.go) 看 `GET` 如何在引擎上注册处理器，再看 [匹配流程](../../sinking-web/route.go) 如何把参数写入 `Context`。
2. 阅读 [Sinking-Admin 的路由](../../sinking-admin/server/app/http/route/app.go)，了解一个应用如何把前台、管理端、支付回调和静态页面分开组织。
3. 查看 [Sinking-Consul 的路由入口](../../sinking-consul/server/app/http/route/route.go)，了解项目如何设置错误响应和绑定监听端口。

[下一篇 · 路由和中间件](routing.md)
