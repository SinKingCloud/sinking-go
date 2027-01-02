<p align="center">
  <a href="doc/README.md"><img src="doc/assets/sinking-go.svg" alt="Sinking-Go — Web, WebSocket, Consul, Admin" width="100%"></a>
</p>

<p align="center">
  <strong>用 Go 写 HTTP 接口、推送实时消息、管理服务与配置。</strong>
</p>

<p align="center">
  <a href="sinking-web/go.mod"><img alt="Go Modules" src="doc/assets/go.svg"></a>
  <a href="LICENSE"><img alt="MIT License" src="doc/assets/license.svg"></a>
  <a href="doc/README.md"><img alt="中文文档" src="doc/assets/docs.svg"></a>
  <a href="doc/examples.md"><img alt="可运行示例" src="doc/assets/examples.svg"></a>
</p>

<p align="center">
  <a href="doc/README.md"><strong>文档中心</strong></a> ·
  <a href="doc/examples.md">运行示例</a> ·
  <a href="doc/sinking-admin/routes.md">接口索引</a> ·
  <a href="doc/contributing.md">参与贡献</a> ·
  <a href="https://github.com/SinKingCloud/sinking-go/issues">反馈问题</a>
</p>

## 选择你的起点

**Sinking-Go** 包含两个可独立引入的 Go 框架和两个完整应用。你可以在已有的 `net/http` 服务里接入 WebSocket，也可以从一个带管理界面的应用开始，沿着真实请求阅读路由、业务逻辑和数据访问代码。

| 项目 | 适用场景 | 快速入口 |
| :--- | :--- | :--- |
| **[Sinking-Web](sinking-web/README.md)** | 构建 HTTP API、处理表单与文件，或把现有服务接到反向代理后面 | [指南](doc/sinking-web/README.md) · [示例](doc/sinking-web/examples/) |
| **[Sinking-WebSocket](sinking-websocket/README.md)** | 管理长连接、按 ID 通知用户、向一组客户端广播 | [指南](doc/sinking-websocket/README.md) · [在线通知](doc/sinking-websocket/push.md) |
| **[Sinking-Consul](sinking-consul/README.md)** | 注册业务实例、发现服务、按分组同步配置，通过 Go 客户端调用服务 | [指南](doc/sinking-consul/README.md) · [Go SDK](doc/sinking-consul/client.md) |
| **[Sinking-Admin](sinking-admin/README.md)** | 在一个进程中运行用户中心与管理后台，处理权限、订单、文件、消息和任务 | [指南](doc/sinking-admin/README.md) · [单体结构](doc/sinking-admin/architecture.md) |

## 试一个真实请求

只需要 Go 和 curl。示例通过本地模块引用仓库里的 Sinking-Web，无需数据库。在终端中执行以下命令。

```bash
git clone https://github.com/SinKingCloud/sinking-go.git
cd sinking-go/doc/sinking-web/examples
go run .
```

在另一个终端查询一本书。

```bash
curl -sS -H 'X-Request-ID: sample-42' \
  'http://127.0.0.1:18080/api/v1/books/42?lang=en'
```

```json
{"id":42,"lang":"en","request_id":"sample-42"}
```

`42` 来自路径，`lang` 来自查询参数，`request_id` 由中间件传给处理函数。对照 [路由入口](doc/sinking-web/examples/main.go) 和 [图书接口](doc/sinking-web/examples/books.go) 就能看到三者怎样组合成响应。

<details>
<summary><strong>再试一次实时推送</strong>　给两个浏览器页面分别发消息</summary>

从仓库根目录启动通知服务。

```bash
cd doc/sinking-websocket/examples
go run ./notify
```

打开 [Alice](http://127.0.0.1:18083/?id=alice) 和 [Bob](http://127.0.0.1:18083/?id=bob)。两个页面登记后，按 [定向通知和广播](doc/sinking-websocket/push.md) 发送消息，对比两个页面收到的内容。也可以使用 [Go 客户端](doc/sinking-websocket/examples/client/main.go) 验证。

</details>

<details>
<summary><strong>读一份业务配置</strong>　离线体验 Consul 客户端</summary>

从仓库根目录运行示例，读取 YAML 中的端口、超时和地区列表。

```bash
cd doc/sinking-consul/examples
go run .
```

接入注册中心后，同一个程序还能 [注册服务、发现可用实例并调用 HTTP RPC](doc/sinking-consul/client.md)。

</details>

## 从框架到应用

| 想了解的实现 | 从这里读起 |
| --- | --- |
| 一个请求如何被解析、校验并送到业务层 | [Web 参数绑定](doc/sinking-web/requests.md) → [Admin 路由表](doc/sinking-admin/routes.md) → [服务与仓储](doc/sinking-admin/architecture.md) |
| 用户在多个页面在线时，如何跨实例投递通知 | [WebSocket 连接管理](doc/sinking-websocket/reference.md) → [Admin 连接凭证](doc/sinking-admin/api.md) → [多实例协作](doc/sinking-admin/operations.md) |
| 两个服务如何共享配置、发现彼此 | [Consul HTTP 接口](doc/sinking-consul/api.md) → [客户端调用](doc/sinking-consul/client.md) → [双节点实验](doc/sinking-consul/cluster.md) |

### 构建应用镜像

两个项目各有独立的 `build/Dockerfile`。构建前请先按对应指南准备前端资源，仓库中的默认首页仅供占位。

| 应用 | 运行依赖 | 构建入口 |
| --- | --- | --- |
| Sinking-Consul | 内嵌 SQLite | [镜像构建](doc/sinking-consul/docker.md) · [Dockerfile](sinking-consul/build/Dockerfile) |
| Sinking-Admin | MySQL 或 PostgreSQL，Redis 缓存，队列可选 Redis 或 NATS JetStream | [镜像构建](doc/sinking-admin/docker.md) · [Dockerfile](sinking-admin/build/Dockerfile) |

## 社区

欢迎通过 [Issues](https://github.com/SinKingCloud/sinking-go/issues) 提交可复现的问题，在 [Discussions](https://github.com/SinKingCloud/sinking-go/discussions) 讨论设计，或按 [贡献指南](doc/contributing.md) 改进代码、示例和文档。

[MIT License](LICENSE) · [SinKingCloud](https://github.com/SinKingCloud)
