# 配置、日常操作与排障

[返回 Consul 目录](README.md) · [首次启动](quickstart.md) · [HTTP 接口](api.md) · [集群](cluster.md)

本页假设已经完成首次启动。所有 `./server` 命令都从该实例的工作目录执行。后台页面需要 [嵌入完整管理界面](quickstart.md)。

## 在控制台发布一份应用配置

1. 访问 [登录页](http://127.0.0.1:5678/#/login)，使用管理账号完成滑块验证。
2. 进入 [配置管理](http://127.0.0.1:5678/#/config)，打开新增配置表单。
3. 分组填 `local-demo`，配置名称填 `catalog.yaml`，类型选 YAML，状态选“正常”。将下面的内容粘贴进编辑器并保存。

```yaml
http:
  port: 8100
  timeout: 2s
  enabled: true
regions: [east, west]
ports: [8100, 8101]
```

在首次启动时的终端查询结果。`AUTH_TOKEN` 取自本机 `auth.token`。

```bash
curl -fsS http://127.0.0.1:5678/api/config/sync \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","last_sync_time":0}'
```

预期在 `data.list` 中找到 `name` 为 `catalog.yaml`、`type` 为 `yaml` 的记录，`content` 是包含换行的字符串。文件名和类型分别保存，按类型解析。服务端检查类型和状态，编辑 YAML 后还应使用客户端确认内容能解析。

用 [Go 示例](client.md) 的 `-watch` 模式持续查看。把 `http.timeout` 改成 `4s`，保存，等待一到两个客户端轮询周期，输出应从 `timeout=2s` 变为 `timeout=4s`。若暂停这份配置，新一轮同步时 `GetConfig` 会提示配置不可用。恢复为“正常”并等待同步即可重新读取。

**批量修改要区分字段省略和空字符串。** 只修改状态时省略 `content`，传入空字符串会清空内容。配置按分组和名称唯一定位。换名时先建新配置、切换业务读取名称并验证，再处理原配置。

## 查看服务节点

进入 [服务节点](http://127.0.0.1:5678/#/node)，按分组和名称筛选。状态分两列。

| 字段 | 取值 | 含义 |
| --- | --- | --- |
| `online_status` | `0` 在线、`1` 离线 | 由注册心跳更新 |
| `status` | `0` 正常、`1` 暂停 | 由管理员控制是否参与发现 |

只有同时在线且正常的实例会进入 `POST /api/node/sync` 的快照。服务节点列表从 SQLite 查询，心跳和新节点先更新内存，每分钟保存一次变更。刚注册后想马上检查发现结果，请先调用同步接口。

需要下线一个实例时，在控制台将它暂停，等待客户端刷新列表，再停止业务进程。删除仍在持续注册的地址后，同一地址可能重新出现。使用同一地址重新注册其他分组或服务名，也会改变原来的归属。

[数据概览](http://127.0.0.1:5678/#/) 展示当前应用监听信息与集群、节点、配置数量。[集群列表](http://127.0.0.1:5678/#/cluster) 展示注册中心成员。[操作日志](http://127.0.0.1:5678/#/log) 可按事件和时间过滤。[系统管理](http://127.0.0.1:5678/#/system) 负责本机站点和界面设置。

## 清理操作日志

打开[操作日志](http://127.0.0.1:5678/#/log)，点击「清理日志」，输入要保留的天数（默认 30 天，至少 1 天），确认后点击「清理」。页面会提示实际删除的条数并刷新列表。

清理会永久删除**当前实例**中超过保留期限的全部操作日志，搜索词和筛选条件不影响清理范围。例如，1 月 31 日 15:00 保留 30 天时，1 月 1 日 15:00 及之后的记录都会保留。清理操作本身也会留下记录。其他集群成员和 `runtime/daemon/server.log` 不受影响。

## 服务自身的配置

配置路径为 `./data/server/application.yml`。可直接使用 [入门示例](quickstart.md) 创建初始文件。参数由 [启动配置](../../sinking-consul/server/bootstrap/conf.go) 和 [系统设置服务](../../sinking-consul/server/app/service/setting/) 管理。

| YAML 键 | 环境变量 | 用途与默认行为 |
| --- | --- | --- |
| `server.host` | `SERVER_HOST` | 默认 `0.0.0.0`，本机实验建议用 `127.0.0.1` |
| `server.port` | `SERVER_PORT` | 默认 `5678`，非正数回退到该端口 |
| `server.mode` | `SERVER_MODE` | 默认 `release`，`dev` 开启调试 |
| `auth.account` | `AUTH_ACCOUNT` | 登录账号，建议用 `user` 设置 |
| `auth.password` | `AUTH_PASSWORD` | bcrypt 哈希。通过 `pwd` 交互设置，不能填明文 |
| `auth.token` | `AUTH_TOKEN` | 非空 API 令牌，应用客户端与集群节点必须匹配 |
| `auth.expire` | `AUTH_EXPIRE` | 管理登录有效期，单位秒，最短 86400 秒 |
| `cluster.local` | `CLUSTER_LOCAL` | 本机对其他节点公布的地址，缺省使用本机 IP 和服务端口 |
| `cluster.nodes` | `CLUSTER_NODES` | 成员列表，支持 YAML 数组或英文逗号分隔的字符串 |

环境变量在读取配置时可覆盖同名文件项。程序通过 Viper 写回当前设置，登录、修改账号、保存界面配置时**环境变量的值也可能写入 YAML**。限制工作目录和备份的访问权限。若命令行修改账号后又恢复为原值，先检查启动环境是否还设置了 `AUTH_ACCOUNT` 或 `AUTH_PASSWORD`。

`auth.session` 由管理登录维护。同一台注册中心重新登录会替换该节点的登录会话。集群不复制本地 YAML，管理界面使用固定节点访问，避免验证码和登录请求落到不同进程。

## 生命周期和账号管理

| 命令 | 行为 |
| --- | --- |
| `./server --help` | 查看命令帮助 |
| `./server run` | 前台运行，适合调试和容器。Ctrl+C 或 SIGTERM 发起平滑退出 |
| `./server start` | 独立后台运行，等待子进程的就绪结果 |
| `./server stop` | 通知当前工作目录对应的实例停止 |
| `./server restart` | 等待旧实例释放资源再启动 |
| `./server user` | 交互修改账号，3 到 20 位字母数字 |
| `./server pwd` | 交互修改密码，6 到 20 个字符且不超过 72 字节 |
| `./server install` | 交互设置账号密码，安装系统自启动并启动服务，需要系统管理权限 |
| `./server uninstall` | 输入 `yes` 确认后停止服务并卸载自启动，保留程序、配置和数据库 |

修改账号或密码会清空文件里的登录会话。运行中的进程仍持有内存配置，建议先停止服务再改，或改完立即重启。系统服务使用固定名称 `sinking-consul`，同机多实例实验请使用独立工作目录和 `start` 命令。

[Daemon](util/daemon/README.md) 使用 [本机通信](util/ipc/README.md) 控制进程，同一实例用同一运行账户和工作目录启停。控制端点位于 `runtime/daemon/control` 对应的位置，Unix 使用套接字和文件锁，Windows 使用命名管道。`start` 最多等待约 10 秒连接端点，就绪总等待上限 2 分钟。等待超时不会强杀进程。

停机时先停止接收新连接，给 HTTP 连接 10 秒完成响应。超时关闭连接后仍会等待处理函数返回，再取消同步、保存最后一批节点和集群状态、排空日志队列，最后关闭 SQLite。备份时请等待停机完成。

## 文件与备份

| 相对路径 | 内容 |
| --- | --- |
| `data/server/application.yml` | 监听、认证、集群、站点和界面设置 |
| `data/server/server.db` | 本机 SQLite 数据库，启动时根据 [SQL 脚本](../../sinking-consul/server/public/sql/install.sql) 补齐表和索引 |
| `runtime/daemon/server.log` | 独立后台进程日志，系统托管时还应检查系统服务日志 |

单机冷备份示例，先确认没有其他进程写入同一目录。

```bash
umask 077
./server stop &&
  tar -czf "consul-$(date +%Y%m%d-%H%M%S).tar.gz" data/server &&
  ./server start
```

恢复时将备份解压到新的空工作目录，核对监听端口、`cluster.local` 和成员地址，再启动该实例。使用早期 `config/` 目录的部署可先用原程序停服，将原 `application.yml` 和 `server.db` 一起迁入新工作目录的 `data/server/`。多节点升级时统一程序版本，确保各成员能理解相同的删除版本。

## 常见现象

| 现象 | 检查方法 |
| --- | --- |
| 首页只有占位内容 | 确认前端构建结果已经复制到参与编译的 `public/dist`，重新编译并启动新程序 |
| 命令提示已运行或未找到实例 | 确认工作目录、运行账户、系统托管状态以及是否已有进程监听同一端口 |
| 服务启动成功但接口返回 `503` | 对照 [认证表](api.md)，确认 `token` 请求头的类型和实际生效的设置 |
| 注册成功却查不到 | 先用 `last_sync_time=0` 查询同组快照，再检查地址是否重复、是否暂停、是否已停止心跳 |
| 配置保存成功但程序读不到 | 核对分组、已转小写的名称、类型、状态和语法，再等待客户端刷新 |
| 节点间偶尔数据不同 | 核对各节点时钟、成员地址、令牌和在线状态，等待一个同步周期（约 30 秒）后再次比较查询结果，参见 [集群排查](cluster.md) |
