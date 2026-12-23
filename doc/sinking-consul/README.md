# Sinking-Consul 使用文档

[返回文档库](../README.md) · [项目首页](../../sinking-consul/README.md) · [示例源码](examples/main.go)

应用通常需要回答两个问题。一是“现在能把请求发给哪个服务实例”，二是“当前环境应该使用哪份配置”。Sinking-Consul 分别用**服务发现**和**配置管理**解决这两个问题。

本目录用一个商品目录服务贯穿示例。注册中心监听 `127.0.0.1:5678`，业务分组为 `local-demo`，服务名为 `catalog`，配置名为 `catalog.yaml`。示例中的地址、名称和配置可以一起使用。

## 按任务阅读

| 目标 | 入口 | 完成后能验证什么 |
| --- | --- | --- |
| 第一次运行 | [源码启动与首次验证](quickstart.md) | 构建后端，设置管理账号，注册并查询一个服务 |
| 只想试试配置解析 | [Go 客户端](client.md) | 离线运行示例，读取端口、超时和数组 |
| 准备容器镜像 | [镜像构建](docker.md) | 打包前端、编译后端并检查镜像元数据 |
| 使用管理界面 | [配置、日常操作与排障](operations.md) | 发布配置、暂停节点、重置账号、查看日志和备份 |
| 对接其他语言 | [HTTP 接口手册](api.md) | 区分 API 令牌与后台登录，按版本同步节点和配置 |
| Go 项目接入 | [注册、发现、配置与 RPC](client.md) | 跑通一个真实的 HTTP RPC，并观察配置变更 |
| 多节点部署 | [双节点实验与同步机制](cluster.md) | 从一个节点注册，在另一个节点发现服务 |
| 开发服务端 | [工具包](util/README.md) | 查找 SQLite、缓存、队列、分页和进程控制的调用方式 |

## 数据如何流转

```text
应用实例 ── 注册地址、续心跳 ──▶ 注册中心 A ◀── 周期同步 ──▶ 注册中心 B
                                    ▲                          ▲
                                    │                          │
管理界面 ── 编辑配置、管理节点 ───────┘          应用客户端 ── 拉取本组服务与配置
```

- **注册中心节点**运行 `sinking-consul/server`，每台有自己的工作目录和 SQLite 文件。集群成员地址写入 `cluster.nodes`。
- **业务服务节点**是被发现的应用实例。地址标识单个实例，同一组中多个不同地址可共用一个服务名。向中心上报地址不会替应用启动 HTTP 服务。
- **分组**用于选择服务和配置。应用按 `group + name` 找配置。分组名称区分大小写，后台创建配置时会把名称转成小写。共享同一个 API 令牌的调用方可以指定不同分组。
- **配置**有两类。控制中心自身的监听地址、账号等保存在本机 `data/server/application.yml`。发布给应用的配置保存在 SQLite 并在集群间同步。
- **同步**由客户端主动轮询。Go 客户端每 5 秒注册、拉服务和拉配置。普通服务心跳按秒记录，客户端用分组变更版本决定是否替换缓存。

## 源码导航

| 入口 | 适合查找的内容 |
| --- | --- |
| [命令](../../sinking-consul/server/app/command/) · [启动](../../sinking-consul/server/bootstrap/) | 工作目录、读取配置、SQLite 建表和服务启停 |
| [路由](../../sinking-consul/server/app/http/route/app.go) · [控制器](../../sinking-consul/server/app/http/controller/) | 接口实际路径、参数和校验规则 |
| [认证](../../sinking-consul/server/app/service/auth/) · [系统设置](../../sinking-consul/server/app/service/setting/) | 登录、密码哈希、管理会话、API 令牌和 YAML 写回 |
| [节点](../../sinking-consul/server/app/service/node/) · [配置](../../sinking-consul/server/app/service/config/) | 业务节点心跳、状态变更和配置版本 |
| [集群](../../sinking-consul/server/app/service/cluster/) · [定时任务](../../sinking-consul/server/app/service/task/) | 成员注册、同步、写锁和落盘周期 |
| [SQLite 脚本](../../sinking-consul/server/public/sql/install.sql) · [仓储](../../sinking-consul/server/app/repository/) | 表、索引和查询 |
| [前端路由](../../sinking-consul/web/config/routes.ts) · [Go 客户端](../../sinking-consul/client/) | 控制台页面、服务发现和配置解析 |
