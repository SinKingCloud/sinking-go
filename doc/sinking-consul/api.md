# HTTP 接口手册

[返回 Consul 目录](README.md) · [首次启动](quickstart.md) · [Go 客户端](client.md) · [路由源码](../../sinking-consul/server/app/http/route/app.go)

[认证和响应](#认证和响应) · [注册与同步](#注册与同步) · [管理登录](#管理登录) · [后台接口](#后台接口) · [成员间接口](#成员间接口)

## 认证和响应

路由通过 `ANY` 注册。本页统一用 `POST` 和 `application/json` 演示，有数组、布尔或嵌套参数时请保持示例中的 JSON 类型。命令沿用 [首次启动](quickstart.md) 的环境，在同一终端执行。

| 接口 | 请求头 `token` 的内容 |
| --- | --- |
| `/auth/info`、`/auth/captcha`、`/auth/login` | 无需登录 |
| `/api/*` | 本机配置中的非空 `auth.token`，本页用 `$AUTH_TOKEN` 表示 |
| `/admin/*`、`/auth/logout` | 登录成功返回的 JWT，直接传字符串，本页用 `$ADMIN_JWT` 表示 |

```bash
BASE=http://127.0.0.1:5678
curl -fsS -X POST "$BASE/api/cluster/testing" -H "token: $AUTH_TOKEN"
```

成功响应示意，时间和请求标识以实际返回为准。

```json
{
  "code": 200,
  "message": "获取成功",
  "data": 1735689600,
  "request_id": "example"
}
```

[常规接口响应](../../sinking-consul/server/app/util/context/response.go) 使用 HTTP 200 包装业务结果。客户端应先处理网络错误与 HTTP 状态，再读取 JSON 的 `code`。

| 业务码 | 含义 | 下一步 |
| --- | --- | --- |
| `200` | 成功 | 读取 `data`，无返回数据时通常为 `{}` |
| `403` | 后台请求未登录 | 通过管理界面登录 |
| `503` | API 令牌无效或缺失，或管理会话已过期 | 核对令牌类型或重新登录 |
| `500` | 参数校验或业务处理失败 | 查看 `message`，保留 `request_id` 用于定位 |

## 注册与同步

普通应用需要下面三个接口。各实例周期性重复注册，每个客户端分别保存服务版本和配置版本。

| 路径 | 必填字段 | 可选字段 | 返回 |
| --- | --- | --- | --- |
| `/api/node/register` | `group`、`name`、`address` 三个非空字符串 | 无 | 注册新地址或刷新心跳 |
| `/api/node/sync` | `group` | `last_sync_time` 整数 | 本组正常且在线的服务快照 |
| `/api/config/sync` | `group` | `last_sync_time` 整数 | 本组正常配置的完整内容 |

```bash
curl -fsS "$BASE/api/node/register" \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","name":"catalog","address":"127.0.0.1:8100"}'

curl -fsS "$BASE/api/node/sync" \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","last_sync_time":0}'

curl -fsS "$BASE/api/config/sync" \
  -H "token: $AUTH_TOKEN" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","last_sync_time":0}'
```

上面第二个请求的 `data` 可以是下面的结构。

```json
{
  "last_operate_time": 1735689600123456,
  "list": [
    {
      "group": "local-demo",
      "name": "catalog",
      "address": "127.0.0.1:8100",
      "online_status": 0,
      "status": 0,
      "last_heart": 1735689600,
      "create_time": "2025-01-01 00:00:00",
      "update_time": "2025-01-01 00:00:00"
    }
  ]
}
```

`last_heart` 是 Unix 秒。`last_operate_time` 是分组的变更标记，按整数原样保存。普通续报心跳可能不会改变这个版本。配置记录包含 `group`、`name`、`type`、`hash`、`content`、`status` 及时间字段，`content` 是原始文本。参阅 [节点模型](../../sinking-consul/server/app/model/node.go) 与 [配置模型](../../sinking-consul/server/app/model/config.go)。

**同步算法**

1. 初次请求发送 `last_sync_time=0`，将返回的数组作为本地快照。
2. 同步成功后，将 `data.last_operate_time` 原样作为该分组、该类数据的下一次 `last_sync_time`。
3. 正版本未变时响应形如 `{"last_operate_time":1735689600123456,"list":null}`，保留本地快照。版本为 0 或版本不同时返回完整数组。`[]` 表示当前无可用记录，应清空本地结果。
4. 网络失败、业务码异常或响应无法解析时，保留上次成功的快照和版本。切换中心后自写客户端可以用 0 重新获取全量。

[注册入口](../../sinking-consul/server/app/http/controller/api/node/register.go) 按地址更新，多个实例要使用各自可达的地址。Go 客户端每 5 秒续报一次。中心会定期把超过 1 分钟未收到有效心跳的节点标为离线。

## 管理登录

管理登录由前端处理滑块和会话。以下字段用于自有管理页面对接，首次使用建议直接打开 [登录页面](http://127.0.0.1:5678/#/login)。

| 路径 | 参数 | 结果 |
| --- | --- | --- |
| `/auth/info` | 无 | 站点标题、名称和界面设置 |
| `/auth/captcha` | `token` 为前端生成的 16 字符验证码标识 | 背景图、滑块图、尺寸与初始坐标等 |
| `/auth/login` | `account`、`password`、验证码标识 `token`、用户滑块结果 `captcha_x` 和 `captcha_y` | 成功时 `data` 为管理 JWT |
| `/auth/logout` | 通过请求头传管理 JWT | 清除本节点的登录会话 |

验证码标识位于**请求体**，作用于单次滑块校验。验证码保存在本机内存中，有效期 10 分钟，校验后需要重新获取。登录和验证码请求应发往同一中心。管理 JWT 和 API 令牌均通过**请求头**传递，二者用途不同。

## 后台接口

以下示例假设管理客户端已经登录，并将当前管理会话保存在其本地变量 `ADMIN_JWT`。直接使用管理界面操作时无需手工传入令牌。

### 列表与分页

| 路径 | 主要筛选字段 |
| --- | --- |
| `/admin/cluster/list` | `keyword`、`address`、`status` |
| `/admin/node/list` | `keyword`、`group`、`name`、`address`、`status`、`online_status` |
| `/admin/config/list` | `keyword`、`group`、`name`、`type`、`hash`、`content`、`status` |
| `/admin/person/log` | `keyword`、`type`、`ip`、`title`、`content` |

```bash
curl -fsS "$BASE/admin/config/list" \
  -H "token: $ADMIN_JWT" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","status":"0","page":1,"page_size":20,"order_by_field":"name","order_by_type":"asc"}'
```

- `page` 大于 0 时按页码查询，返回 `total`、`page`、`page_size` 和 `list`。`page_size` 允许 1 到 1000，缺省或超出范围时取 20。
- 省略 `page` 或设为 0 时按游标查询。`has_more` 为真时，将 `next_cursor_id` 和返回的 `next_cursor_last_id` 分别作为下一次的 `cursor_id`、`cursor_last_id`，保持相同筛选和排序。
- 创建时间和更新时间支持 `create_time_start`、`create_time_end`、`update_time_start`、`update_time_end`，使用 `2026-01-01 00:00:00` 形式。排序字段由各控制器限定，排序方向为 `asc` 或 `desc`。详见 [分页工具](util/page/README.md)。

### 清理操作日志

`/admin/person/log` 默认查询日志。管理页面使用 `POST` 提交清理请求。接口按 `action` 区分操作，已登录的 `GET` 请求携带 `action=clear` 和有效的 `day` 也会执行删除。查询时请省略 `action` 或设为 `list`。

`day` 为要保留的天数，必须是正整数。请将 `action` 和 `day` 放在同一处。有请求体时，接口只从请求体读取这两个字段。下面的请求会永久删除当前实例中创建时间早于 30 天前的全部操作日志，列表筛选条件不参与清理。

```bash
curl -fsS "$BASE/admin/person/log" \
  -H "token: $ADMIN_JWT" -H 'Content-Type: application/json' \
  -d '{"action":"clear","day":30}'
```

成功时 `code` 为 200，`data.deleted` 为实际删除条数，没有过期记录时为 0。清理每批最多删除 10,000 条。若中途失败，已完成的批次不会回滚，`code` 为 500，`data.deleted` 仍会返回已删除条数。清理结果会写入操作日志。

### 配置增删改查

| 路径 | 请求体要点 |
| --- | --- |
| `/admin/config/create` | `group`、`name`、`type` 必填。`content` 为文本，`status` **为数字**，0 正常，1 暂停 |
| `/admin/config/info` | 按 `group` 和 `name` 查询详情 |
| `/admin/config/update` | `keys` 为 1 至 1000 个分组名称对象。另传 `type`、`content` 或 `status`，更新状态**为字符串** |
| `/admin/config/delete` | `keys` 为 1 至 1000 个分组名称对象。先核对目标和内容再删除 |

在新的测试分组中创建配置。若已按控制台示例创建同名配置，请跳过创建，直接查询。

```bash
curl -fsS "$BASE/admin/config/create" \
  -H "token: $ADMIN_JWT" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","name":"catalog.yaml","type":"yaml","status":0,"content":"http:\n  port: 8100\n  timeout: 2s\n  enabled: true\nregions: [east, west]\nports: [8100, 8101]\n"}'

curl -fsS "$BASE/admin/config/info" \
  -H "token: $ADMIN_JWT" -H 'Content-Type: application/json' \
  -d '{"group":"local-demo","name":"catalog.yaml"}'
```

允许的类型为 `text`、`json`、`yaml`、`ini`、`toml`、`properties`。后台创建时会将配置名转成小写。以下是仅暂停该配置的请求体，发往 `/admin/config/update`。恢复时将 `"1"` 改成 `"0"`。省略 `content` 保留原文，传 `""` 会清空。

```json
{"keys":[{"group":"local-demo","name":"catalog.yaml"}],"status":"1"}
```

### 服务节点与系统

| 路径 | 参数与行为 |
| --- | --- |
| `/admin/node/update` | `{"addresses":["127.0.0.1:8100"],"status":"1"}` 暂停，`"0"` 恢复。一次传 1 至 1000 个不同地址 |
| `/admin/node/delete` | 传 `addresses` 数组。仍活跃的业务进程可重新注册 |
| `/admin/system/overview` | 返回本机监听信息、集群、节点和配置统计 |
| `/admin/system/enum` | `{"name":"config"}` 查配置类型和状态，也支持 `node`、`cluster`、`log` |
| `/admin/system/config` | `{"action":"get","group":"ui"}` 读本站外观。写入用 `action=set`，传 `configs` 键值对象数组，分组支持 `web` 和 `ui` |
| `/admin/person/info` | 返回当前账号、登录 IP 和时间 |
| `/admin/person/password` | `password` 为新密码，修改本机管理密码 |

## 成员间接口

这些路径使用同一个 API 令牌。普通业务集成使用前文三个注册、同步接口即可。成员写入需要配合集群的版本和锁，管理操作走 `/admin/*` 让服务端协调各成员。

| 路径 | 主要用途 |
| --- | --- |
| `/api/cluster/testing` | 返回当前中心 Unix 秒时间戳，供客户端选择中心 |
| `/api/cluster/register` | 上报注册中心成员的 `address`，刷新成员心跳 |
| `/api/cluster/node` | 传 `cursor` 对象按 `epoch`、`revision` 返回节点变化、心跳和删除记录。省略游标时返回列表 |
| `/api/cluster/config` | `sync`、`show_content` 为布尔值，`keys` 可按组和名称筛选同步内容。同步模式包含删除版本 |
| `/api/cluster/lock` | `owner` 标识写操作，`status` 为 0 加锁、1 解锁 |
| `/api/cluster/create` | 在成员间同步 `config` 或 `node` 数据 |
| `/api/cluster/update` | 同步配置变更 `changes`、节点状态 `nodes` 与 `node_version` |
| `/api/cluster/delete` | 同步配置删除记录 `configs` 或节点列表 `nodes` 与删除版本 |

服务间数据结构和版本处理以 [集群控制器](../../sinking-consul/server/app/http/controller/api/cluster/) 和 [同步实现](../../sinking-consul/server/app/service/cluster/sync.go) 为准。
