# 源码启动与首次验证

[返回 Consul 目录](README.md) · [镜像构建](docker.md) · [配置与运维](operations.md)

本页用 Linux/macOS 的终端在本机跑通服务注册。需要 Go 1.26.0 或更高版本、curl、OpenSSL 和空闲的 5678 端口。服务端使用内嵌 SQLite。想只验证接口时，可以跳过前端构建。

## 1. 构建到独立工作目录

在 `sinking-go` 仓库根目录运行。下面用 `mktemp` 创建一个新目录，避免读取或覆盖仓库内的本地配置和数据库。后续命令在**同一个终端**执行。

```bash
ROOT="$PWD"
WORK="$(mktemp -d)"
umask 077
printf '工作目录 %s\n' "$WORK"
(cd "$ROOT/sinking-consul/server" && go build -o "$WORK/server" .)
cd "$WORK"
./server --help
```

如果准备长期运行，请将 `WORK` 设为单独的持久化目录，并事先创建。程序按工作目录定位配置、数据库和后台进程控制端点。

## 2. 设置登录信息和 API 令牌

以下命令在新的工作目录内创建最小配置，服务只监听本机。令牌随机生成，供本页的 curl 命令和 Go 示例共用。**已有配置时请编辑原文件，避免覆盖。**

```bash
mkdir -p data/server
export AUTH_TOKEN="$(openssl rand -hex 32)"
cat > data/server/application.yml <<YAML
server:
  host: 127.0.0.1
  port: 5678
  mode: release
auth:
  token: "$AUTH_TOKEN"
  expire: 86400
cluster:
  local: "127.0.0.1:5678"
  nodes:
    - "127.0.0.1:5678"
YAML

./server user
./server pwd
```

先输入 3 到 20 位字母数字账号，再按提示输入两次密码。命令会将密码哈希写入配置。这里的账号和密码用于浏览器登录，`AUTH_TOKEN` 用于服务发现、配置同步和集群通信。没有预设的通用管理员密码。账号或密码为空时，首次通过滑块的登录请求会初始化两项，请在对外开放前设置好两项。

## 3. 启动和检查

```bash
./server start
BASE=http://127.0.0.1:5678
curl -fsS "$BASE/auth/info"
curl -fsS -X POST -H "token: $AUTH_TOKEN" "$BASE/api/cluster/testing"
```

第一条请求返回站点信息，第二条成功时 JSON 中 `code` 为 `200`，`data` 是整数形式的 Unix 秒时间戳。curl 的 `-f` 只会检查 HTTP 状态，请同时检查响应体的 `code`。若启动失败，先查看 `runtime/daemon/server.log`。也可以停掉后台进程，再用 `./server run` 在前台看日志。

## 4. 注册一个业务实例

这一步模拟服务发一次心跳。`127.0.0.1:8100` 是演示用业务地址，只上报记录，不会在这个端口启动进程。

```bash
curl -fsS "$BASE/api/node/register" \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","name":"catalog","address":"127.0.0.1:8100"}'

curl -fsS "$BASE/api/node/sync" \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","last_sync_time":0}'
```

注册响应含 `"message":"注册成功"`。第二个响应的 `data.list` 中应有 `catalog`，其 `online_status` 和 `status` 均为 `0`。只登记一次，超过一分钟未续报后，下一轮离线检查会将它移出可发现列表。

## 5. 跑通真实的 Go 服务

例子使用独立模块，通过相对路径引用仓库中的客户端。它会监听本地随机端口，注册自身，通过服务发现找到自己，然后发送一个 HTTP RPC 请求。

```bash
(cd "$ROOT/doc/sinking-consul/examples" && go run . -servers 127.0.0.1:5678)
```

如果看到中心地址、`echo-` 开头的服务名和“你好，小林”，说明服务发现与调用都正常。新库还没有 `catalog.yaml`，示例随后会提示配置暂不可用。可以在 [管理界面发布这份配置](operations.md)，再按 [客户端示例](client.md) 观察自动同步。

## 6. 嵌入完整管理界面

仓库的 [服务端静态目录](../../sinking-consul/server/public/dist/) 只带占位页。需要管理界面时，先构建 [Web 项目](../../sinking-consul/web/) 并把 `web/dist` 的**内容**复制到 `server/public/dist`，再编译 Go。下列命令使用 Node.js 24 和 Yarn Classic。为避免将前端产物写回源码目录，这里在工作目录复制服务端源码进行构建。

```bash
(cd "$ROOT/sinking-consul/web" && yarn install --frozen-lockfile && yarn build)
BUILD="$(mktemp -d)"
SRC="$ROOT/sinking-consul/server"
cp -R "$SRC/app" "$SRC/bootstrap" "$SRC/global" "$SRC/public" "$BUILD/"
cp "$SRC/go.mod" "$SRC/go.sum" "$SRC/main.go" "$BUILD/"
cp -R "$ROOT/sinking-consul/web/dist/." "$BUILD/public/dist/"
(cd "$BUILD" && go build -o "$WORK/server.new" .)
cd "$WORK"
./server stop && mv server.new server && ./server start
```

打开 [管理登录页](http://127.0.0.1:5678/#/login)，用第 2 步设置的账号、密码和滑块登录。修改了前端代码时需要重新构建并嵌入。独立开发界面可在 [defaultSettings.ts](../../sinking-consul/web/config/defaultSettings.ts) 将 `gateway` 指向开发用服务地址，运行 `yarn dev`，默认前端端口为 9002。发布同源版本时将 `gateway` 恢复为空字符串。

## 7. 结束演示

```bash
cd "$WORK"
./server stop
unset AUTH_TOKEN
```

程序会保留 `data/server/`。再次启动时请使用同一工作目录。多机部署见 [集群指南](cluster.md)，完整请求参数见 [HTTP 接口手册](api.md)。
