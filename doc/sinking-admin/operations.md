# 运行配置、多实例协作与排障

[Admin 目录](README.md) · [开发指南](quickstart.md) · [任务与消息](workflows.md)

本文以已经配置好数据库、Redis 和账号的实例为例。下表可用于核对本机运行参数。

## 配置从哪里读

[LoadConf](../../sinking-admin/server/bootstrap/conf.go) 以进程工作目录为起点，读取 `data/server/application.yml`。缺少文件时会写入默认值。环境变量覆盖文件里的同名项，环境变量中的密码不会由这段启动代码写回文件。

| 配置项 | 环境变量 | 程序默认值 |
| --- | --- | --- |
| `server.mode` | `SERVER_MODE` | `release`，`dev` 打开调试模式 |
| `server.host`、`server.port` | `SERVER_HOST`、`SERVER_PORT` | `0.0.0.0`、`1000` |
| `mysql.master`、`mysql.slave` | `MYSQL_MASTER`、`MYSQL_SLAVE` | `127.0.0.1`、空字符串 |
| `mysql.port` | `MYSQL_PORT` | `3306` |
| `mysql.name` | `MYSQL_NAME` | `sinking_admin` |
| `mysql.user`、`mysql.pwd` | `MYSQL_USER`、`MYSQL_PWD` | `root`、空密码 |
| `redis.host`、`redis.port` | `REDIS_HOST`、`REDIS_PORT` | `127.0.0.1`、`6379` |
| `redis.db`、`redis.pwd` | `REDIS_DB`、`REDIS_PWD` | `0`、空密码 |

其中 `server`、`mysql`、`redis` 是 YAML 顶层分组。例如只调整本机监听端口时，配置片段如下，其余连接信息沿用已有环境。

```yaml
server:
  mode: release
  host: 127.0.0.1
  port: 1001
```

本地连接配置和业务配置分开保存。网站、界面、通道等业务数据通过后台管理，同一集群各节点读取同一 MySQL 库。

## MySQL 和 Redis 节点配置

多个 Admin 实例可以共用一个 MySQL 主库和一个 Redis 单机实例。需要分担数据库查询或接入已有 Redis Cluster 时，可分别调整两组地址。`mysql.master`、`mysql.slave` 和 `redis.host` 都是字符串，多个地址用英文逗号分隔。单个地址写成 `主机:端口` 时使用指定端口，只写主机时使用对应的 `port`。

**单库和单机 Redis** 适合本地开发。下面只列地址字段，账号、密码和库名沿用现有配置。

```yaml
mysql:
  master: "127.0.0.1"
  slave: ""
  port: 3306
redis:
  host: "127.0.0.1"
  port: 6379
  db: 0
```

**一主两从和 Redis Cluster** 适合已配置好 MySQL 复制和 Redis 集群的环境。以下示例中的主机名需要替换为应用能访问的地址。

```yaml
mysql:
  master: "mysql-primary"
  slave: "mysql-read-1,mysql-read-2:3307"
  port: 3306
redis:
  host: "redis-1,redis-2,redis-3:6380"
  port: 6379
  db: 0
```

- MySQL 写入和事务走 `mysql-primary:3306`，普通查询在 `mysql-read-1:3306` 与 `mysql-read-2:3307` 间随机分配。留空 `slave` 时，普通查询也走主库。填写多个主库前，先确认它们可以对同一份数据提供写服务。详见 [MySQL 读写分离](util/database/README.md#读写分离)。
- Redis 客户端通过 `redis-1:6379`、`redis-2:6379` 和 `redis-3:6380` 发现集群。多地址模式要求节点属于同一个 Redis Cluster，`redis.db` 只能为 `0`。应用还需要能访问集群返回的各节点地址。详见 [Redis 连接](util/redis/README.md#初始化与连接归属)。

如果用环境变量覆盖文件，上面这组地址也可这样设置。

```bash
export MYSQL_MASTER="mysql-primary"
export MYSQL_SLAVE="mysql-read-1,mysql-read-2:3307"
export MYSQL_PORT=3306
export REDIS_HOST="redis-1,redis-2,redis-3:6380"
export REDIS_PORT=6379
export REDIS_DB=0
```

## 进程与停机顺序

使用同一运行账户，在同一工作目录执行启停命令。前台用 `./server run`，按 `Ctrl+C` 或发送 `SIGTERM` 即可退出。后台用 `./server start`，用 `./server stop` 停止，或用 `./server restart` 等旧实例清理完资源后重新启动。

[Daemon](util/daemon/README.md) 通过 [本机进程通信](util/ipc/README.md) 防止重复启动、通知就绪和请求停止。每个实例独占 `runtime/daemon/control` 对应的本机端点。Unix 使用套接字和文件锁，Windows 使用命名管道。

`start` 最多等待约 10 秒连接控制端点，从尝试连接到 HTTP 服务就绪的总等待时间上限为 2 分钟。等待超时不会强制终止进程。独立后台进程的日志写入 `runtime/daemon/server.log`，由系统服务托管时请检查对应的服务日志。

停机时先停止接收新请求，给现有 HTTP 连接 10 秒完成响应。超时会断开连接，仍会等待请求处理函数返回。随后停止计划任务调度和实例心跳，等待已领取的消息处理完成，断开 WebSocket，最后释放 MySQL 和 Redis 连接。

## 多实例如何协作

多个实例使用相同版本的程序、相同的 MySQL 主从配置和同一套 Redis 数据。单机 Redis 的库号也要一致。每个实例使用自己的工作目录，同机部署时分配不同端口。保持节点时钟和时区一致，在负载均衡器上转发 HTTP 和 `/socket` 的 WebSocket 升级请求，覆盖客户端提供的来源 IP 头。网站、通道和用户配置由 MySQL 共享。

JWT 签名密钥固定在 [`constant.JwtKey`](../../sinking-admin/server/app/constant/jwt.go)。同一集群使用相同的编译产物。密钥会随源码和可执行文件分发，请限制两者的访问权限。

- 不同环境应隔离 Redis 数据。单机可分配独立逻辑库，Redis Cluster 只使用 DB 0。启用持久化并避免淘汰队列、锁和 ID 计数器。运行中不要清空该库。仪表盘保留各服务的统计字段，数值表示存活的单体实例数。
- 每个进程在首次接入时创建并复用一个 WebSocket Server，负责本进程接入的连接。同一会话可以打开多个页面，定向推送按节点转发一次，再分发给该节点上的所有对应连接。每条连接独立续期和注销。正常停机时先停止队列转发，再向本机连接发送 1001 关闭帧，3 秒后强制关闭剩余连接，等待路由清理后再释放 Redis。进程异常退出时，路由最多保留 5 分钟。
- 每个节点加载计划任务，按任务、触发时刻和表达式去重入队。自动任务执行前校验当前表达式，按任务和触发时刻防止重复执行。禁止并发的任务执行期间持有可续期的 Redis 锁。任务变更通过广播通知，各节点每分钟从 MySQL 校对任务配置。脚本可能在任意节点执行，各节点需准备相同的运行环境。
- Redis Streams 消费成功后确认，运行中的消费者会续期。空闲超过 30 秒的待处理消息可由其他节点接管，连续三次消费失败后转入对应的 `:dead` 流。WebSocket 实时通知和任务重载使用发布订阅。
- 同一执行编号有一小时的防重标记。进程在脚本执行中途退出时，应核对任务日志和实际结果再决定是否补跑。涉及外部系统的脚本需自行处理幂等。

## 多实例共享本地文件

使用[本地存储通道](workflows.md#创建本地存储通道和上传场景)时，在每个实例的 `data/storage/` 挂载同一个可读写的共享目录，保留相同的目录结构。挂载范围要包含完整文件和分片工作区。MySQL 保存通道配置和文件记录，Redis 协调上传，两者都不保存文件内容。各实例的 `runtime/daemon/` 仍然独立。

例如通道的 `path` 为 `uploads`，节点 A 和 B 的 `data/storage/uploads/` 应指向同一份数据，两个实例的运行账号都要能读写其中的 `.parts/` 分片目录。用 A [上传图片](workflows.md#在指定场景上传文件)，把返回的预览路径拼到 B 的地址后，检查能否读取同一张图片。再用一个新文件在 A 发起分片上传并上传第一片，向 B 提交同一 `upload_id` 的 `status` 请求，确认 `uploaded_parts` 含有 `1`。

本地分片合并成功或通过工具包取消任务后会清理对应的分片目录。中途关闭页面会保留分片，方便下次续传。对于确认已放弃的任务，可在停止相关上传后单独清理它在 `.parts/` 下的目录。更改通道目录会使未完成的任务失效。

## 验证两个运行中的节点

假设两个节点分别监听本机的 1000、1001 端口。先绕过负载均衡器逐一验证 HTTP，再看管理后台的实例统计。

```bash
for port in 1000 1001; do
  python3 doc/sinking-admin/examples/check.py "http://127.0.0.1:$port"
done
```

每个实例都会向 Redis 的 `sinking-admin:nodes` 写入独立心跳，间隔 10 秒，异常退出的记录由其余实例清理。具体见 [Admin 心跳](../../sinking-admin/server/app/service/admin/dashboard.go)。同一时刻检查任务日志时，应按任务 ID 和计划触发时间核对，手动运行会单独生成执行编号。

## 从现象定位问题

| 现象 | 优先检查 | 相关实现 |
| --- | --- | --- |
| 同一台机器上第二个进程提示已经运行 | 两个进程是否共用工作目录，端口是否重复 | [Daemon](util/daemon/README.md) |
| MySQL 写入成功后立即查询仍是旧值 | 核对从库复制延迟。需要在同一事务内确认结果时，始终使用事务句柄 `tx` 查询 | [读写分离](util/database/README.md#读写分离) |
| Redis 多地址连接失败 | 检查 `REDIS_DB=0`、地址是否属于同一个集群、节点公布的主机和端口是否可达 | [Redis 连接](util/redis/README.md#初始化与连接归属) |
| 登录后切换实例需要再次登录 | 实例是否使用同一构建、同一 MySQL、相同 Redis 设置，机器时钟是否一致 | [JWT](util/jwt/README.md) |
| 站点能访问，WebSocket 连不上 | 代理是否转发升级头与子协议，每次重连是否申请了新的连接凭证 | [连接过程](api.md) |
| 换节点后本地文件无法预览或分片进度丢失 | 检查各节点的 `data/storage/` 是否挂载了同一共享目录，进程能否读写文件和分片工作区 | [多实例共享本地文件](#多实例共享本地文件) |
| 能查分片进度，合并时却提示登录失效 | `status` 只校验 JWT，`finish` 还要检查会话和账户状态。确认会话仍有效，后台请求同时携带管理员令牌和 `is_admin=true` | [上传登录校验](workflows.md#在指定场景上传文件) |
| 定时任务修改后某个节点未立即更新 | 检查重载广播和下一次 MySQL 校对。确认时区、表达式及任务状态 | [调度生命周期](../../sinking-admin/server/app/service/task/lifecycle.go) |
| 订单已支付但余额没有变化 | 按订单 ID 查订单日志和余额明细，核对到账事务是否提交 | [支付流程](workflows.md) |
| 持续出现消息重试 | 查看消费错误、处理时长与对应的死信流，先确认业务结果再处理 | [队列工具](util/queue/README.md) |
