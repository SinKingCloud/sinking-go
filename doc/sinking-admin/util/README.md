# util 工具使用索引

[文档库](../../README.md) · [Sinking-Admin](../README.md) · [源码](../../../sinking-admin/server/app/util)

[Sinking-Admin](../README.md) 的工具包与服务共用 [server/go.mod](../../../sinking-admin/server/go.mod)。导入路径以 `server/app/util/` 开头，例如 `server/app/util/queue`。从下表进入对应 README，可查看调用示例、参数单位和错误处理。

## 请求、身份与校验

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [context](context/README.md) | 编写控制器，读取用户、绑定参数和返回统一响应 | `HandleFunc`、`ValidatorAll`、`ValidatePage` |
| [validator](validator/README.md) | 校验已填充的结构体 | `Check` 也可用于[命令行输入](../../../sinking-admin/server/app/command/account.go) |
| [jwt](jwt/README.md) | 生成与解析登录令牌 | [登录中间件](../../../sinking-admin/server/app/http/middleware/check.go) 还会检查会话和账号状态 |
| [captcha](captcha/README.md) | 生成和校验滑块验证码 | [Verify](../../../sinking-admin/server/app/service/verify/captcha.go) 管理验证码状态 |
| [ip](ip/README.md) | 为会话和日志补充归属地 | `Query` 按地址类型选择内嵌的 IPv4 或 IPv6 库 |

## 数据库、分页和缓存

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [database](database/README.md) | MySQL 和 PostgreSQL 主从读写分离、事务与连接池 | [启动流程](../../../sinking-admin/server/bootstrap/database.go) 按配置调用 `NewMysql` 或 `NewPostgresSql`，数据表见[单体结构](../architecture.md) |
| [repository](repository/README.md) | 在单表仓储中复用分页查询 | `Repository[T].SelectPage` 负责查询和生成下一页位置 |
| [page](page/README.md) | 传递分页请求与响应 | `Query` 和 `Result[T]` 支持页码和游标两种模式 |
| [cache](cache/README.md) | 向业务服务注入缓存能力 | `cache.Interface` 的过期时间单位为毫秒 |
| [redis](redis/README.md) | Redis 连接、缓存、计数和分布式锁 | [启动时](../../../sinking-admin/server/bootstrap/cache.go) 创建共享客户端，选择 Redis 队列时复用缓存连接 |

列表接口按 [context](context/README.md) → [page](page/README.md) → [repository](repository/README.md) 的顺序阅读。控制器限制排序字段，服务确定用户可见范围，仓储执行查询。改变筛选条件或排序后，从第一页重新请求。

## 消息、调度与进程

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [queue](queue/README.md) | 在实例间投递任务或广播通知 | 支持 Redis Streams 和 Pub/Sub，或使用 NATS JetStream 处理单播和广播。业务队列在 [app/queue](../../../sinking-admin/server/app/queue/queue.go) 注册 |
| [cron](cron/README.md) | 在进程内按表达式调度函数 | 多实例任务使用 [Task](../../../sinking-admin/server/app/service/task/lifecycle.go) 调度和投递，执行和去重见[任务消费者](../../../sinking-admin/server/app/service/task/queue.go) |
| [cmd](cmd/README.md) | 执行受控脚本并收集日志 | `NewScriptExec` 的调用方式见[计划任务执行逻辑](../../../sinking-admin/server/app/service/task/job.go) |
| [daemon](daemon/README.md) | 管理前后台进程、就绪通知、重启和系统自启动 | [命令入口](../../../sinking-admin/server/app/command/server.go) 创建管理器，[HTTP 服务](../../../sinking-admin/server/app/http/http.go) 通知就绪 |
| [ipc](ipc/README.md) | 在同一台机器上的进程间建立连接 | [守护进程](../../../sinking-admin/server/app/util/daemon/control.go) 通过 Unix 套接字或 Windows 命名管道查询状态、等待就绪和停止服务 |
| [platform](platform/README.md) | 安装系统服务前检查当前权限 | `CheckPrivilege` 返回错误时交给命令入口处理 |

## 文件、外部平台和基础类型

| 包 | 什么时候用 | 入口或注意点 |
| --- | --- | --- |
| [file](file/README.md) | 管理本地文件和目录 | `NewDisk` 使用调用方提供的根目录 |
| [storage](storage/README.md) | 操作本地文件和阿里云 OSS，支持分片续传、本地读取和 OSS 临时链接 | [存储服务](../../../sinking-admin/server/app/service/storage/client.go) 从通道配置创建客户端 |
| [aliyun](aliyun/README.md) | 发送短信、邮件，核验企业和个人身份 | `New` 创建四个客户端，验证码业务见 [Verify](../../../sinking-admin/server/app/service/verify/verify.go) |
| [pay](pay/README.md) | 生成支付链接、解析回调、查单 | [支付服务](../../../sinking-admin/server/app/service/pay/gateway.go) 选择通道，接入方使用[统一回调路由](../../../sinking-admin/server/app/http/route/app.go) |
| [str](str/README.md) | 转换字符串、字节、时间和 JSON，生成业务 ID | 数据库时间字段用 `DateTime`，雪花 ID 依赖 Redis 初始化 |

## IP 库维护专用

普通业务只需 [ip](ip/README.md)。只有维护文件格式、加载流程和查询器时才会直接用到以下子包。

| 包 | 用途 |
| --- | --- |
| [ip/czdb](ip/czdb/README.md) | 加载库文件、选择内存或 B 树查询模式、读取原始结果 |
| [ip/czdb/constant](ip/czdb/constant/README.md) | 文件头偏移、数据库类型、查询模式 |
| [ip/czdb/byteUtil](ip/czdb/byteUtil/README.md) | 按字段宽度读写小端整数 |
| [ip/czdb/entity](ip/czdb/entity/README.md) | 文件头、索引和地区数据块 |
| [ip/czdb/hyperHeaderDecoder](ip/czdb/hyperHeaderDecoder/README.md) | 读取并校验头部，定位主体 |
| [ip/czdb/aesECB](ip/czdb/aesECB/README.md) | 兼容现有 CZDB 文件格式 |

## 使用示例

各包示例以独立函数为主。在 `server` 模块内使用时，将需要的函数和导入放入自己的包。连接数据库、发送消息、支付、上传文件或运行脚本的示例可能触发真实操作，请在隔离环境使用测试配置。

应用启动和资源释放顺序见 [app.Run](../../../sinking-admin/server/app/app.go)、[service.Close](../../../sinking-admin/server/app/service/service.go) 和 [bootstrap.Close](../../../sinking-admin/server/bootstrap/bootstrap.go)。
