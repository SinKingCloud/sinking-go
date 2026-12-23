# 文件和模板

[返回文档库](../README.md) · [Sinking-Web 首页](README.md) · [参数绑定和响应](requests.md) · [下一篇 · 运行服务和转发请求](deployment.md)

本页使用 [main.go](examples/main.go) 注册的文件接口和 [files.go](examples/files.go) 中的处理函数。开两个终端，都从仓库根目录进入 `doc/sinking-web/examples`。在终端 A 执行 `go run .`，其余命令在终端 B 运行。这个工作目录同时包含 `assets/guide.txt` 和 `views/welcome.tmpl`。

## 先试一次上传

```sh
curl -sS -F 'file=@assets/guide.txt' http://127.0.0.1:18080/upload
# {"bytes":20}

curl -sS -F 'files=@assets/guide.txt' -F 'files=@assets/guide.txt' \
  http://127.0.0.1:18080/uploads
# {"bytes":40,"count":2}
```

`curl -F` 自动设置含边界参数的 `multipart/form-data` 请求头。例子中单文件字段叫 `file`，多文件重复提交 `files`。文件为 LF 换行时占 20 字节。多文件接口只统计个数与大小，单文件接口在临时目录保存后立即清理，两者都不会留下上传文件。

### 读取并保存单个文件

```go
r.POST("/upload", func(c *web.Context) {
    c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20)
    file, err := c.FormFile("file")
    if err != nil {
        c.Fail(400, "请检查上传的文件")
        return
    }
    dir, err := os.MkdirTemp("", "sinking-web-")
    if err != nil {
        c.Fail(500, "创建目录失败")
        return
    }
    defer os.RemoveAll(dir)
    if err := c.SaveUploadedFile(file, filepath.Join(dir, "data")); err != nil {
        c.Fail(500, "文件保存失败")
        return
    }
    c.JSON(200, web.H{"bytes": file.Size})
})
```

此片段额外使用 `net/http`、`os`、`path/filepath`。`FormFile` 返回文件头，包含 `Filename`、`Size` 和 `Header`。想读取内容时调用 `file.Open()` 并关闭返回的文件。`SaveUploadedFile` 会打开源文件，再调用 `os.Create` 创建目标文件。父目录必须存在，重名的文件会被截断。

需要保留文件时，请把临时目录改为应用管理的持久化目录，生成独立的存储名，并移除演示用的自动清理。用户提交的 `Filename` 可以用于展示，服务器自己决定保存路径。

### 处理多个文件

```go
form, err := c.MultipartForm()
if err != nil {
    c.Fail(400, "上传格式错误")
    return
}
files := form.File["files"]
if len(files) == 0 {
    c.Fail(400, "至少提交一个 files 字段")
    return
}
var size int64
for _, file := range files {
    size += file.Size
}
c.JSON(200, web.H{"bytes": size, "count": len(files)})
```

例如还需要同时提交文件说明时，在 `curl` 命令中增加 `-F 'note=会议资料'`，处理器可通过 `form.Value["note"]` 取得对应的字符串切片。

### 区分内存额度和请求大小

| 设置 | 生效范围 | 本例行为 |
| --- | --- | --- |
| `r.MaxMultipartMemory` | multipart 文件解析时在内存中保留的数据量，默认 32 MiB | 示例设置为 1 MiB，超出时可使用临时文件 |
| `http.MaxBytesReader` | 整个请求体，包含表单字段和分隔符 | 单文件与多文件接口都设置为 4 MiB |
| `file.Size` | 单个已解析文件的字节数 | 可在保存前按业务规则逐个判断 |

完整示例用 `errors.As` 判断 `*http.MaxBytesError`，超限时返回 413。可用下面的本地命令生成 5 MiB 数据并通过标准输入上传，无需在磁盘上准备大文件。

```sh
head -c 5242880 /dev/zero | curl -sS -F 'file=@-;filename=sample.bin' \
  http://127.0.0.1:18080/upload
# {"code":413,"message":"整个请求不能超过 4 MiB"}
```

## 公开静态目录并提供下载

```go
r.Static("/assets", "./assets")
r.GET("/download", func(c *web.Context) {
    c.SetHeader("Content-Disposition", `attachment; filename="guide.txt"`)
    http.ServeFile(c.Writer, c.Request, "assets/guide.txt")
})
```

静态目录以进程工作目录为基准。`Static` 通过 `http.FileServer` 和 `http.StripPrefix` 把 `GET /assets/guide.txt` 交给本地的 `assets/guide.txt`。只将需要公开的文件放到这个目录。直接访问 `/assets` 时没有匹配到通配符内容，可以单独注册入口页面。

```sh
curl -sS http://127.0.0.1:18080/assets/guide.txt
# Hello, Sinking-Web!

curl -i http://127.0.0.1:18080/download
```

第二个请求会看到 `Content-Disposition: attachment; filename="guide.txt"`。这两个地址读取同一个示例文件，下载接口多设置了附件响应头。

## 渲染 HTML 模板

`SetFuncMap` 必须在 `LoadHtmlGlob` 前调用。片段用 `html/template` 和 `strings` 注册了一个转大写函数。

```go
r.SetFuncMap(template.FuncMap{"upper": strings.ToUpper})
r.LoadHtmlGlob("views/*.tmpl")
r.GET("/welcome", func(c *web.Context) {
    c.HTML(200, "welcome.tmpl", web.H{"name": c.DefaultQuery("name", "Go")})
})
```

[views/welcome.tmpl](examples/views/welcome.tmpl) 的内容只有一行。

```html
<h1>Hello, {{upper .name}}!</h1>
```

```sh
curl -sS 'http://127.0.0.1:18080/welcome?name=alice'
# <h1>Hello, ALICE!</h1>
```

`c.HTML` 的第二个参数是模板名。要直接发送 HTML 字节，可设置 `c.SetHeader(web.ContentType, web.ContentTypeHtml)` 后调用 `c.Data`。`LoadHtmlGlob` 使用 `template.Must` 解析模板，启动时出现 `pattern matches no files` 一类报错时，先检查当前目录和匹配模式。

源码可查 [文件上传与输出](../../sinking-web/context.go) 和 [模板与静态目录注册](../../sinking-web/sinking.go)。
