# 双节点实验与同步机制

[返回 Consul 目录](README.md) · [运行参数](operations.md) · [HTTP 接口](api.md) · [客户端](client.md)

两个注册中心各自维护 SQLite、内存状态、管理账号和控制端点。它们通过 HTTP 注册、交换节点变化、同步应用配置。下面在一台机器上启动两个进程，用节点 A 上报服务，再从节点 B 查询。

## 1. 准备两个独立实例

从仓库根目录执行。示例使用 `15678`、`15679`，可和首次启动的 `5678` 同时运行。后续命令在同一终端执行。

```bash
ROOT="$PWD"
LAB="$(mktemp -d)"
umask 077
printf '实验目录 %s\n' "$LAB"
(cd "$ROOT/sinking-consul/server" && go build -o "$LAB/server" .)
export AUTH_TOKEN="$(openssl rand -hex 32)"
export SERVER_HOST=127.0.0.1
export CLUSTER_NODES=127.0.0.1:15678,127.0.0.1:15679
mkdir -p "$LAB/a" "$LAB/b"

(cd "$LAB/a" && SERVER_PORT=15678 CLUSTER_LOCAL=127.0.0.1:15678 ../server start)
(cd "$LAB/b" && SERVER_PORT=15679 CLUSTER_LOCAL=127.0.0.1:15679 ../server start)
```

此例仅在回环地址试用 API。若需要开放管理界面，先为每个实例设置自己的管理账号和密码，见 [首次启动](quickstart.md)。启动 A 时 B 暂未就绪，A 的日志中可能出现首次连接失败，后续会定时重试。

## 2. 检查两个节点是否可用

```bash
for port in 15678 15679; do
  curl -fsS -X POST -H "token: $AUTH_TOKEN" \
    "http://127.0.0.1:$port/api/cluster/testing"
  printf '\n'
done
```

两次响应均应有 `code=200` 和一个 Unix 秒时间戳。这一步验证两个服务的 HTTP 接口和令牌。跨节点数据同步需要下一步单独验证。

## 3. 在 A 注册，在 B 发现

```bash
curl -fsS http://127.0.0.1:15678/api/node/register \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","name":"catalog","address":"127.0.0.1:8100"}'

curl -fsS http://127.0.0.1:15679/api/node/sync \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","last_sync_time":0}'
```

B 的首次查询可能返回空数组。等约 30 秒再执行第二条命令，应能找到 `catalog`。只注册一次会在心跳超时后离线。要观察长期运行的实例，可以执行下面的示例，让它每 5 秒续报。按 Ctrl+C 结束。

```bash
(cd "$ROOT/doc/sinking-consul/examples" && \
  go run . -servers 127.0.0.1:15678,127.0.0.1:15679 -watch)
```

示例会输出选中的中心、业务实例地址、一次 RPC 的返回值。如果没有发布 `catalog.yaml`，它会提示配置暂不可用。若已经在 A 发布了这份配置，可在 B 的 `POST /api/config/sync` 验证内容，具体请求见 [接口手册](api.md)。

## 4. 停止实验

```bash
(cd "$LAB/b" && ../server stop)
(cd "$LAB/a" && ../server stop)
unset AUTH_TOKEN SERVER_HOST CLUSTER_NODES
```

如果之前在同一终端运行过其他示例，本页生成的 `AUTH_TOKEN` 只属于这个实验集群。切回原服务时请恢复原环境。

## 多机配置

在两台机器上分别编辑自己的 `data/server/application.yml`。以下 YAML 展示监听和成员设置，另为两台机器配置相同的非空 `auth.token` 或 `AUTH_TOKEN`。IP 请替换为实际可达的内网地址。

**A 机器**

```yaml
server:
  host: 192.168.1.10
  port: 5678
cluster:
  local: "192.168.1.10:5678"
  nodes:
    - "192.168.1.10:5678"
    - "192.168.1.11:5678"
```

**B 机器**

```yaml
server:
  host: 192.168.1.11
  port: 5678
cluster:
  local: "192.168.1.11:5678"
  nodes:
    - "192.168.1.10:5678"
    - "192.168.1.11:5678"
```

- `server.host` 指定本机监听地址。`cluster.local` 是其他成员用来访问本机的地址，应与成员列表中对应项完全一致。跨主机部署时不要把回环地址或 `0.0.0.0` 当作可达地址。
- 每台机器使用独立的工作目录和 SQLite 文件。请保持节点时钟一致，配置和节点管理变更依赖版本时间。
- 新成员加入时更新各机成员列表及客户端的候选地址，再逐个重启并观察同步。移除时先停目标节点，再更新其他成员配置。启动时会按本地列表清理不再使用的地址，仍在线的旧成员可能通过注册重新出现。
- 注册中心将未带协议的成员地址按 HTTP 处理。API 令牌同时用于集群内部操作，请在可信网络中部署，并限制对控制端口的访问。

## 等待多久、失败后怎么看

| 事件 | 周期或条件 | 可见结果 |
| --- | --- | --- |
| Go 客户端注册、拉节点和拉配置 | 首次连接时尝试，此后分别每 5 秒 | SDK 读取的是进程内快照 |
| 注册中心向其他成员注册 | 启动立即执行，此后每 10 秒 | 成员收到心跳后标记在线 |
| 离线检测 | 每 10 秒检查一次，距最后有效心跳超过 1 分钟 | 普通服务从发现列表移除，集群成员停止参与在线写入协调 |
| 注册中心之间周期同步 | 每 30 秒向在线成员发起 | 节点按游标拉取，配置先比较元数据再拉变更内容 |
| 保存节点和集群状态 | 每分钟，正常停机再保存一次 | SQLite 管理列表可能稍晚于内存内的发现结果 |
| 管理界面创建、修改、删除 | 保存时协调在线成员，主动广播 | 配置会先在本地事务提交，再通知其他在线成员 |

[集群写入逻辑](../../sinking-consul/server/app/service/cluster/lock.go) 会先锁定本机与当时在线的其他成员，再执行本机变更、广播结果、按持有者解锁。后台定时同步遇到写锁会跳过本轮。等待已开始的同步最多 8 秒，单次跨节点 HTTP 请求超时 10 秒，写锁有 5 分钟有效期。

遇到“本地已保存，集群同步失败”，先查询发起节点确认最新内容，再检查其他节点网络和令牌。各节点的 SQLite 没有跨库原子提交。不要连续重复创建相同配置。网络恢复后等待周期同步，并逐个核对结果。配置同步会比较版本，删除信息也带版本，避免离线成员把更早的内容重新发布。

开发时可直接查阅 [定时调度](../../sinking-consul/server/app/service/task/sync.go)、[同步请求](../../sinking-consul/server/app/service/cluster/sync.go)、[节点变更](../../sinking-consul/server/app/service/node/sync.go) 和 [配置版本](../../sinking-consul/server/app/service/config/business.go)。
