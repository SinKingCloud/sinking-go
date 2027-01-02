# Sinking-Go 文档库

[仓库首页](../README.md) · [可运行示例](examples.md) · [参与贡献](contributing.md)

第一次使用可以先选一个目标。四个项目都有独立入口，运行某个示例只需准备对应的依赖。

| 我想做什么 | 从这里开始 | 运行后能看到什么 |
| --- | --- | --- |
| 用 Go 写一个 HTTP 接口 | [Sinking-Web](sinking-web/README.md) | 发出请求，查看路径参数、JSON 绑定和响应 |
| 给浏览器推送消息 | [Sinking-WebSocket](sinking-websocket/README.md) | 两个标签页分别接收定向消息和广播 |
| 让服务找到彼此，集中管理配置 | [Sinking-Consul](sinking-consul/README.md) | 注册一个服务，查询地址，读取配置并发起 RPC |
| 运行带前后台的单体系统 | [Sinking-Admin](sinking-admin/README.md) | 构建镜像，检查已有实例的站点、枚举和权限 |
| 对照代码查工具包用法 | [Admin 工具包](sinking-admin/util/README.md) · [Consul 工具包](sinking-consul/util/README.md) | 查看函数签名、参数单位、使用示例和实际调用位置 |

## 按问题找答案

### HTTP 与实时消息

- **路由匹配和鉴权顺序**见 [路由与中间件](sinking-web/routing.md)。要从请求中取值或返回错误，接着读 [参数绑定与响应](sinking-web/requests.md)。
- **上传文件或提供网页**见 [文件与模板](sinking-web/files.md)。已有 Go 服务需要接入框架、转发请求或处理关闭信号时，读 [部署与代理](sinking-web/deployment.md)。
- **第一条 WebSocket 消息**从 [浏览器回显](sinking-websocket/quickstart.md) 开始。再试 [按 ID 发送和广播](sinking-websocket/push.md)，最后对照 [接口与选项](sinking-websocket/reference.md) 和 [停机与排障](sinking-websocket/operations.md)。
- **应用里的跨节点推送**由 Admin 在连接管理之外维护 Redis 路由。见 [Admin 连接流程](sinking-admin/api.md) 和 [多实例部署](sinking-admin/operations.md)。

### 服务治理与单体应用

| 主题 | Consul | Admin |
| --- | --- | --- |
| 构建 | [源码运行](sinking-consul/quickstart.md) · [构建镜像](sinking-consul/docker.md) | [前后端构建](sinking-admin/quickstart.md) · [构建镜像](sinking-admin/docker.md) |
| 业务操作 | [管理节点和配置](sinking-consul/operations.md) | [菜单、权限、任务、文件和支付](sinking-admin/workflows.md) |
| 接口 | [HTTP 手册](sinking-consul/api.md) · [Go 客户端](sinking-consul/client.md) | [调用示例](sinking-admin/api.md) · [完整路由表](sinking-admin/routes.md) |
| 扩容 | [双节点注册与同步](sinking-consul/cluster.md) | [共用数据库、Redis 和消息队列](sinking-admin/operations.md) |
| 阅读源码 | [组件与数据流](sinking-consul/README.md) | [目录、服务与数据表](sinking-admin/architecture.md) |

Consul 节点各自持有 SQLite 文件，通过集群接口同步。Admin 实例共享数据库、Redis 和消息队列，可独立运行，无需先部署 Consul。两个应用都有名为 `server` 的 Go 模块，工具包也有同名目录，使用示例时先确认自己所在的项目。

## 阅读与验证

- [示例页](examples.md) 列出工作目录、端口、命令和预期结果。示例使用仓库里的源码，修改后重新运行即可观察变化。
- 各页中的相对路径从页面标明的目录起算。命令按 Bash 或 Zsh 编写，带 `curl` 的例子通常需要另开一个终端。
- 文档中指向 `.go`、`.ts`、`.sql` 的链接直接打开本仓库实现。离线阅读可从本目录的 `README.md` 开始，用支持 Markdown 相对链接的编辑器打开。
