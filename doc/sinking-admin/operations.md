# 运行配置、多实例协作与排障

[Admin 目录](README.md) · [开发指南](quickstart.md) · [任务与消息](workflows.md)

本文以已经配置好数据库、Redis 和账号的实例为例。下表可用于核对本机运行参数。

## 配置从哪里读

[LoadConf](../../sinking-admin/server/bootstrap/conf.go) 从进程工作目录读取 `data/server/application.yml`，只为 `server.mode`、`server.host` 和 `server.port` 设置默认值。文件缺失时不会自动创建。已有文件无法读取或解析时，启动会报错。

[启动流程](../../sinking-admin/server/bootstrap/bootstrap.go)根据 `database.driver` 检查所选数据库的主库地址（`mysql.master` 或 `postgres.master`）和 Redis 地址 `redis.host`。非空环境变量优先于文件值。已有 MySQL 和 Redis 配置未指定驱动时，继续使用 MySQL 数据库和 Redis 队列。

- 任一地址缺失、为空或只有空白字符时，进入[网页安装](quickstart.md#首次网页安装)。
- 两个地址都已配置时，直接连接 Redis 和所选数据库，按 `queue.driver` 初始化消息队列。选择 NATS 时还需填写 `nats.host` 并启用 JetStream。连接失败会报错退出，不会开放安装页。此流程不会补建表或重置超级管理员。

网页安装会把所选驱动和连接信息（含密码或令牌）写入文件，保留其他配置。超级管理员密码和运行时的环境变量覆盖值不会写回文件。请限制文件访问权限并持久化保存。连接参数与已设置的环境变量冲突时，页面会提示对应的变量名。

| 配置项 | 环境变量 | 运行时默认值 |
| --- | --- | --- |
| `server.mode` | `SERVER_MODE` | `release`，`dev` 打开调试模式 |
| `server.host`、`server.port` | `SERVER_HOST`、`SERVER_PORT` | `0.0.0.0`、`1000` |
| `database.driver` | `DATABASE_DRIVER` | 默认 `mysql`，可选 `postgres` |
| `mysql.master`、`mysql.slave` | `MYSQL_MASTER`、`MYSQL_SLAVE` | 主库无默认地址，从库可留空 |
| `mysql.port` | `MYSQL_PORT` | `3306` |
| `mysql.name` | `MYSQL_NAME` | `sinking_admin` |
| `mysql.user`、`mysql.pwd` | `MYSQL_USER`、`MYSQL_PWD` | `root`、空密码 |
| `postgres.master`、`postgres.slave` | `POSTGRES_MASTER`、`POSTGRES_SLAVE` | 主库无默认地址，从库可留空 |
| `postgres.port` | `POSTGRES_PORT` | `5432` |
| `postgres.name` | `POSTGRES_NAME` | `sinking_admin` |
| `postgres.user`、`postgres.pwd` | `POSTGRES_USER`、`POSTGRES_PWD` | `postgres`、空密码 |
| `redis.host`、`redis.port` | `REDIS_HOST`、`REDIS_PORT` | 无默认地址，端口为 `6379` |
| `redis.db`、`redis.pwd` | `REDIS_DB`、`REDIS_PWD` | `0`、空密码 |
| `queue.driver` | `QUEUE_DRIVER` | 默认 `redis`，可选 `nats` |
| `nats.host`、`nats.port` | `NATS_HOST`、`NATS_PORT` | 无默认地址，端口为 `4222` |
| `nats.user`、`nats.pwd` | `NATS_USER`、`NATS_PWD` | 默认均为空。使用令牌时用户名留空，令牌填入 `nats.pwd` |

例如首次安装前，可以在 `data/server/application.yml` 中只设置监听地址和端口。未通过环境变量提供数据库和缓存地址时，启动后打开 [http://127.0.0.1:1001/](http://127.0.0.1:1001/) 即可安装。

```yaml
server:
  host: 127.0.0.1
  port: 1001
```

本地连接配置和业务配置分开保存。网站、界面、通道等业务数据通过后台管理，同一集群各节点读取同一业务库。

## 数据库、缓存和队列配置

数据库和队列可以独立选择。以下示例用于已经初始化过的业务库，连接密码可通过环境变量提供。更换驱动前需自行迁移业务数据或处理积压消息，程序不会在两种数据库或两套队列之间复制数据。

MySQL 和 PostgreSQL 的 `master`、`slave` 分别填写主库、从库的主机名，多个主机用英文逗号分隔，同一组节点共用端口、账号、密码和库名。`redis.host` 填一个主机名或 IP，端口单独填在 `redis.port`。IPv6 地址可填写 `::1` 或 `[::1]`。

**MySQL 和 Redis 队列** 适合本地开发。这里使用默认账号和库名，队列复用缓存连接。

```yaml
database:
  driver: mysql
mysql:
  master: "127.0.0.1"
  slave: ""
  port: 3306
redis:
  host: "127.0.0.1"
  port: 6379
  db: 0
queue:
  driver: redis
```

**PostgreSQL 主从、Redis 缓存和 NATS 队列** 适合已配置数据库复制的环境。以下主机名需要替换为应用能访问的地址。

```yaml
database:
  driver: postgres
postgres:
  master: "pg-primary"
  slave: "pg-read-1,pg-read-2"
  port: 5432
  name: "sinking_admin"
  user: "admin_app"
redis:
  host: "redis-shared"
  port: 6379
  db: 0
queue:
  driver: nats
nats:
  host: "nats-1,nats-2"
  port: 4222
  user: "admin_app"
```

- 写入和事务走 `pg-primary:5432`，普通查询在 `pg-read-1:5432` 与 `pg-read-2:5432` 间随机分配。留空 `slave` 时，普通查询也走主库。填写多个主库前，先确认它们可以对同一份数据提供写服务。详见[读写分离](util/database/README.md#读写分离)。
- 各实例连接 `redis-shared:6379` 并使用相同的库号，共享缓存、锁和 WebSocket 路由。详见 [Redis 连接](util/redis/README.md#初始化与连接归属)。
- `nats-1` 和 `nats-2` 属于同一 NATS 集群。账号需能查询 JetStream、创建文件流和持久消费者并发布、订阅相关主题。使用令牌时移除示例里的 `nats.user`，通过 `NATS_PWD` 提供令牌。详见[队列配置](util/queue/README.md#注册与绑定)。

如果用环境变量覆盖文件，上面这组地址也可这样设置。

```bash
export DATABASE_DRIVER=postgres
export POSTGRES_MASTER="pg-primary"
export POSTGRES_SLAVE="pg-read-1,pg-read-2"
export POSTGRES_PORT=5432
export POSTGRES_USER="admin_app"
export REDIS_HOST="redis-shared"
export REDIS_PORT=6379
export REDIS_DB=0
export QUEUE_DRIVER=nats
export NATS_HOST="nats-1,nats-2"
export NATS_PORT=4222
export NATS_USER="admin_app"
```

## 进程与停机顺序

使用同一运行账户，在同一工作目录执行启停命令。前台用 `./server run`，按 `Ctrl+C` 或发送 `SIGTERM` 即可退出。后台用 `./server start`，用 `./server stop` 停止，或用 `./server restart` 等旧实例清理完资源后重新启动。

首次安装请用 `run` 或 `start` 打开网页安装入口。`./server install` 用于设置登录账号密码并安装系统自启动。它和重置账号的 `./server user`、重置密码的 `./server pwd` 都需要配置好两个地址，并提前初始化数据库表。

[Daemon](util/daemon/README.md) 通过 [本机进程通信](util/ipc/README.md) 防止重复启动、通知就绪和请求停止。每个实例独占 `runtime/daemon/control` 对应的本机端点。Unix 使用套接字和文件锁，Windows 使用命名管道。

`start` 最多等待约 10 秒连接控制端点，从尝试连接到 HTTP 服务就绪的总等待时间上限为 2 分钟。等待超时不会强制终止进程。独立后台进程的日志写入 `runtime/daemon/server.log`，由系统服务托管时请检查对应的服务日志。

停机时先停止接收新请求，给现有 HTTP 连接 10 秒完成响应。超时会断开连接，仍会等待请求处理函数返回。随后停止投递和领取计划任务，等待已开始的任务结束，将仍在等锁的任务重新投递。停止实例心跳并排空其他本地队列后，关闭共享的 NATS 连接（如有），断开 WebSocket，最后释放数据库和 Redis 连接。

## 多实例如何协作

多个实例使用相同版本的程序、相同的数据库主从配置、相同的 Redis 实例与库号，并统一队列驱动。使用 NATS 时，各节点要连接同一个 NATS 集群和账号空间。每个实例使用自己的工作目录，同机部署时分配不同端口。保持节点时钟和时区一致，在负载均衡器上转发 HTTP 和 `/socket` 的 WebSocket 升级请求，覆盖客户端提供的来源 IP 头。

JWT 签名密钥固定在 [`constant.JwtKey`](../../sinking-admin/server/app/constant/jwt.go)。同一集群使用相同的编译产物。密钥会随源码和可执行文件分发，请限制两者的访问权限。

- Redis 发布订阅跨逻辑库可见，生产与测试环境应使用独立的 Redis 实例。Admin 与 Sinking-Cloud 都使用 JetStream 的 `SINKING_QUEUE` 流。两套应用或不同环境共用同一个 NATS 账户时，同名主题的消费者会互相收取消息。请使用独立的 NATS 账户或集群隔离。
- 启用持久化并避免淘汰队列、锁和 ID 计数器。运行中不要清空 Redis。仪表盘保留各服务的统计字段，数值表示存活的单体实例数。
- 每个进程在首次接入时创建并复用一个 WebSocket Server，负责本进程接入的连接。同一会话可以打开多个页面，定向推送按节点转发一次，再分发给该节点上的所有对应连接。每条连接独立续期和注销。正常停机时先停止队列转发，再向本机连接发送 1001 关闭帧，3 秒后强制关闭剩余连接，等待路由清理后再释放 Redis。进程异常退出时，路由最多保留 5 分钟。
- 每个节点加载计划任务，按任务、触发时刻和表达式去重入队。自动任务执行前校验当前表达式，按任务和触发时刻防止重复执行。禁止并发的任务在执行前获取一小时有效的 Redis 锁，任务完成后释放。任务变更通过广播通知，各节点每分钟从数据库校对任务配置。脚本可能在任意节点执行，各节点需准备相同的运行环境。
- 单播消息进入本地队列后即向 Redis Streams 或 JetStream 确认。未确认消息可能重投，已确认消息在业务处理失败时不会自动重投。WebSocket 节点转发和任务重载使用在线广播。详见[单播确认时机](util/queue/README.md#单播确认时机)。
- 同一执行编号有一小时的防重标记。进程在脚本执行中途退出时，应核对任务日志和实际结果再决定是否补跑。涉及外部系统的脚本需自行处理幂等。

## 多实例共享本地文件

使用[本地存储通道](workflows.md#创建本地存储通道和上传场景)时，在每个实例的 `data/storage/` 挂载同一个可读写的共享目录，保留相同的目录结构。挂载范围要包含完整文件和分片工作区。数据库保存通道配置和文件记录，Redis 协调上传，两者都不保存文件内容。各实例的 `runtime/daemon/` 仍然独立。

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
| 重启后又看到安装页 | 核对工作目录及 `data/server/application.yml` 挂载位置，确认所选驱动对应的主库地址和 `redis.host` 已设置 | [启动检查](../../sinking-admin/server/bootstrap/bootstrap.go) |
| 同一台机器上第二个进程提示已经运行 | 两个进程是否共用工作目录，端口是否重复 | [Daemon](util/daemon/README.md) |
| PostgreSQL 自动建库失败 | 检查能否连接首个主库的 `postgres` 库，并确认账号有建库权限。也可以预先建好目标空库 | [安装时建库](../../sinking-admin/server/app/http/controller/install/database.go) |
| 数据库写入成功后立即查询仍是旧值 | 核对从库复制延迟。需要在同一事务内确认结果时，始终使用事务句柄 `tx` 查询 | [读写分离](util/database/README.md#读写分离) |
| Redis 连接失败 | 确认 `REDIS_HOST` 只填一个主机，检查 `REDIS_PORT`、密码和库号 | [Redis 连接](util/redis/README.md#初始化与连接归属) |
| NATS 连接测试成功但业务队列启动失败 | 检查 JetStream 文件存储配额、流和消费者的创建权限，以及发布和订阅权限 | [NATS 队列](../../sinking-admin/server/app/util/queue/nats.go) |
| 登录后切换实例需要再次登录 | 实例是否使用同一构建、同一数据库、相同 Redis 设置，机器时钟是否一致 | [JWT](util/jwt/README.md) |
| 站点能访问，WebSocket 连不上 | 代理是否转发升级头与子协议，每次重连是否申请了新的连接凭证 | [连接过程](api.md) |
| 换节点后本地文件无法预览或分片进度丢失 | 检查各节点的 `data/storage/` 是否挂载了同一共享目录，进程能否读写文件和分片工作区 | [多实例共享本地文件](#多实例共享本地文件) |
| 能查分片进度，合并时却提示登录失效 | `status` 只校验 JWT，`finish` 还要检查会话和账户状态。确认会话仍有效，后台请求同时携带管理员令牌和 `is_admin=true` | [上传登录校验](workflows.md#在指定场景上传文件) |
| 定时任务修改后某个节点未立即更新 | 检查重载广播和下一次数据库校对。确认时区、表达式及任务状态 | [调度生命周期](../../sinking-admin/server/app/service/task/lifecycle.go) |
| 订单已支付但余额没有变化 | 按订单 ID 查订单日志和余额明细，核对到账事务是否提交 | [支付流程](workflows.md) |
| 消息已确认但没有业务结果 | 检查本地消费处理和进程退出记录，核对实际结果后再决定是否补发 | [队列工具](util/queue/README.md) |
