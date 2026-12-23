# 可运行示例

[返回文档库](README.md)

以下例子分别演示一个实际结果。Web、WebSocket 和 Consul 的 Go 示例各自有 `go.mod`，通过相对路径引用仓库中的模块。需要把仓库克隆完整，首次构建可能会下载依赖。

```bash
git clone https://github.com/SinKingCloud/sinking-go.git
cd sinking-go
go version
```

已有代码时直接进入仓库即可。下面每一个小节都从仓库根目录开始，圆括号里的 `cd` 只影响当前命令。前三组示例可用 Go 1.27.4 运行，具体版本见各项目的 `go.mod`。第四组使用 Python 3 检查已有的 Admin 实例。

## 1. 让一个接口返回 JSON

终端 A 启动 [Web 示例](sinking-web/examples/main.go)。

```bash
(cd doc/sinking-web/examples && go run .)
```

终端 B 请求图书信息。

```bash
curl -fsS -H 'X-Request-ID: sample-42' \
  'http://127.0.0.1:18080/api/v1/books/42?lang=en'
```

预期收到 `{"id":42,"lang":"en","request_id":"sample-42"}`。把路径里的 `42` 改成 `7`，再把 `lang=en` 改成 `lang=zh`，观察两个字段分别如何变化。下一步可尝试 [表单和 JSON](sinking-web/requests.md) 或 [上传文件](sinking-web/files.md)。

## 2. 在两个页面之间推送消息

```bash
(cd doc/sinking-websocket/examples && go run ./notify)
```

分别打开 [alice](http://127.0.0.1:18083/?id=alice) 和 [bob](http://127.0.0.1:18083/?id=bob)。两边都登记后，按 [在线通知示例](sinking-websocket/push.md) 发送一次单播、一次广播。只有指定的页面应收到单播，两边都应收到广播。

要从单条连接开始，运行 `(cd doc/sinking-websocket/examples && go run ./echo)`，打开 [回显页面](http://127.0.0.1:18082/)。详见 [回显服务和命令行客户端](sinking-websocket/quickstart.md)。

## 3. 从本地配置到服务发现

```bash
(cd doc/sinking-consul/examples && go run .)
```

[示例程序](sinking-consul/examples/main.go) 直接解析内置的 YAML，可以看到端口、超时和地区列表，无需启动注册中心。

接着按 [源码入门](sinking-consul/quickstart.md) 启动中心。在已设置 `AUTH_TOKEN` 的终端里指定地址，观察服务注册、发现和 RPC 调用。

```bash
(cd doc/sinking-consul/examples && go run . -servers 127.0.0.1:5678)
```

## 4. 检查已有的 Admin 实例

以下示例假设已有一个监听 1000 端口的开发实例。在仓库根目录运行检查，只需 Python 3 标准库。也可以把示例地址换成自己的服务地址。

```bash
python3 doc/sinking-admin/examples/check.py http://127.0.0.1:1000
```

检查程序依次请求网站信息、枚举数据和需要登录的任务列表。前两项应返回业务码 `200`，最后一项应返回 `403`。最后一项用来验证匿名请求会被登录中间件拦截。

## 端口和停止方式

| 示例 | 本机端口 | 停止方式 |
| --- | --- | --- |
| Web 与代理 | 18080、18081 | 各自的前台终端按 `Ctrl+C` |
| WebSocket 回显、通知 | 18082、18083 | 各自的前台终端按 `Ctrl+C` |
| Consul | 5678 | 前台按 `Ctrl+C`，后台从同一工作目录执行 `./server stop` |
| Admin | 1000 | 前台按 `Ctrl+C`，后台从同一工作目录执行 `./server stop` |
| 两个应用的前端开发服务 | 9002 | 分别启动，或在不同的端口运行 Umi |
