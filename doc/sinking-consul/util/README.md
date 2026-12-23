# util 工具使用索引

[文档库](../../README.md) · [Sinking-Consul](../README.md) · [源码](../../../sinking-consul/server/app/util)

[Sinking-Consul](../README.md) 的工具包与服务共用 [server/go.mod](../../../sinking-consul/server/go.mod)。导入路径以 `server/app/util/` 开头，例如 `server/app/util/cache`。下表链接到各包的示例、参数说明和使用限制。

## 请求、身份和节点地址

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [context](context/README.md) | 绑定请求参数、读取登录信息和返回统一响应 | `HandleFunc`、`ValidatorAll`、`ValidatePage` |
| [validator](validator/README.md) | 校验已填充的结构体 | `Check` 也用于[命令行输入](../../../sinking-consul/server/app/command/account.go) |
| [jwt](jwt/README.md) | 生成与解析管理端登录令牌 | [中间件](../../../sinking-consul/server/app/http/middleware/check.go) 分别处理后台登录和集群 API 的令牌 |
| [captcha](captcha/README.md) | 生成图片或滑块验证码 | 业务侧的缓存和校验见 [Auth](../../../sinking-consul/server/app/service/auth/captcha.go) |
| [ip](ip/README.md) | 选择本机地址、枚举网卡和转换 IPv4 地址 | [集群服务](../../../sinking-consul/server/app/service/cluster/business.go) 优先使用 `cluster.local`，缺省时调用 `GetLocalIP` |

## 数据库、分页和缓存

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [database](database/README.md) | 连接本地 SQLite 并执行事务 | [启动时](../../../sinking-consul/server/bootstrap/database.go) 使用 `NewSqlite` 打开文件，补齐表和索引 |
| [repository](repository/README.md) | 在具体仓储中复用分页查询 | `Repository[T].SelectPage` 支持单列和联合定位列 |
| [page](page/README.md) | 传递分页请求与响应 | `Query` 选择页码或游标模式，`New` 创建 `Result[T]` |
| [cache](cache/README.md) | 缓存验证码、地址和本地状态 | [NewCache](../../../sinking-consul/server/bootstrap/cache.go) 使用 `time.Duration`，数据和锁仅在当前进程有效 |

列表查询可从 [context](context/README.md) 的 `ValidatePage` 开始，接着看 [page](page/README.md) 中的游标字段，最后查看 [repository](repository/README.md) 的排序和定位规则。

## 后台任务和进程

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [queue](queue/README.md) | 在进程内异步消费消息 | [集群同步任务](../../../sinking-consul/server/app/service/task/task.go) 使用 `RegisterMemoryUnicast`，停止时等待队列收尾 |
| [job](job/README.md) | 配置生产者和并发消费者 | 当前 `Task.Run` 无法正常结束，需要等待任务完成时使用 [queue](queue/README.md) |
| [daemon](daemon/README.md) | 管理前后台进程、就绪通知、重启和系统自启动 | [命令入口](../../../sinking-consul/server/app/command/server.go) 创建管理器，[HTTP 服务](../../../sinking-consul/server/app/http/route/server.go) 通知就绪 |
| [ipc](ipc/README.md) | 在同一台机器上的进程间建立连接 | [守护进程](../../../sinking-consul/server/app/util/daemon/control.go) 通过 Unix 套接字或 Windows 命名管道查询状态、等待就绪和停止服务 |
| [platform](platform/README.md) | 安装系统服务前检查当前权限 | `CheckPrivilege` 返回错误时交给命令入口处理 |

## 文件与基础类型

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [file](file/README.md) | 管理本地目录和文件 | `NewDisk` 使用调用方提供的根目录 |
| [str](str/README.md) | 转换字符串、字节、时间和 JSON，生成 ID | 字节工具入口为 `NetByteTool`，时间字段可使用 `DateTime` |

## 使用示例

各包示例以独立函数为主，复制到 `server` 模块内时合并导入。涉及数据库和进程管理的示例请使用临时工作目录，以免影响正在运行的实例。

服务启停见 [app.Run](../../../sinking-consul/server/app/app.go) 和 [service.Close](../../../sinking-consul/server/app/service/service.go)。定时同步与最终保存分别见 [sync.go](../../../sinking-consul/server/app/service/task/sync.go) 和 [save.go](../../../sinking-consul/server/app/service/task/save.go)。HTTP 监听和关闭逻辑位于 [app/http/route](../../../sinking-consul/server/app/http/route/server.go)。
