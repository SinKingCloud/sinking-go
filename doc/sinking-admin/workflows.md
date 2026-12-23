# 后台业务操作示例

[Admin 目录](README.md) · [调用约定与登录](api.md) · [完整路由表](routes.md)

以下示例面向已运行的开发实例。需要登录的操作使用有相应权限的测试账号。示例中的页面 ID、角色 ID 和用户 ID 都是演示值，提交前应换成自己环境中查询到的值。

## 给一个角色开放任务列表

目标是让运营同事能查看任务列表。先把四种标识分清楚。

| 对象 | 示例值 | 来自哪里 |
| --- | --- | --- |
| 页面标识 | `admin.system.cron` | [前端页面定义](../../sinking-admin/web/src/utils/permission.ts) |
| 控件标识 | `admin.system.cron:list` | 同一文件中的列表操作 |
| 接口路径 | `/admin/cron/list` | [HTTP 路由](../../sinking-admin/server/app/http/route/app.go) |
| 权限编码 | `admin:cron:list` | [RBAC 服务](../../sinking-admin/server/app/service/rbac/register.go)根据完整路由路径生成 |

**1. 核对权限。** 通过 `/admin/permission/list` 查询 `{"code":"admin:cron:list","page":1}`，确认路径与权限编码对应。启动时只同步内置接口权限，页面和控件由业务自行配置。

**2. 添加页面。** 先查询 `/admin/menu/list` 看是否已有相同编码。缺少页面时，向 `/admin/menu/create` 发送以下数据。`type` 为 0、1、2 时分别表示目录、页面、控件，`status: 0` 表示启用。

```json
{"parent_id":0,"code":"admin.system.cron","name":"任务管理","type":1,"sort":10,"status":0}
```

**3. 在页面下添加控件。** 创建接口返回成功后，再查菜单树获得页面 ID。假设页面 ID 为 `12`，继续向 `/admin/menu/create` 提交以下内容。控件必须属于页面，权限编码绑定在控件上。

```json
{
  "parent_id": 12,
  "code": "admin.system.cron:list",
  "name": "查看任务列表",
  "type": 2,
  "status": 0,
  "permission_codes": ["admin:cron:list"]
}
```

**4. 选中页面与控件。** 用 `/admin/role/menu` 获取可授权的树。假设控件 ID 为 `13`，在 `/admin/role/create` 中提交 `{"name":"任务查看员","status":1,"menu_ids":[12,13]}`，先创建禁用角色。创建接口对整数 `status` 使用 `required` 校验，直接传 `0` 会被判为空。通过 `/admin/role/list` 查到角色 ID 后，例如 `3`，向 `/admin/role/update` 提交 `{"id":3,"status":"0"}` 启用角色。

**5. 分配给测试管理员。** 例如测试管理员 ID 为 `7`，新角色 ID 为 `3`，通过 `/admin/master/role` 提交 `{"id":7,"role_ids":[3]}`。该操作提交完整角色集合，已有角色需要一起传入。使用普通测试管理员验证，超级管理员会直接通过权限检查。

重新打开任务页面。`/admin/page/control` 接收 `{"code":"admin.system.cron"}`，应能查询到列表控件。`/admin/cron/list` 应成功。未授予执行、删除等权限时，对应操作不应出现在可用控件中。角色有多个时，还需检查其他角色授权。

## 用一条日志验证调度链路

管理员可以在任务管理页创建以下测试任务，也可通过 `/admin/cron/create` 提交相同内容。示例使用 POSIX Shell，只打印一行固定文本。建议在隔离的开发环境验证，脚本由实际消费任务的服务进程执行。

```json
{
  "name": "验证任务日志",
  "type": 0,
  "spec": "0 */5 * * * *",
  "script": "echo task-ok",
  "status": 1,
  "concurrent": 1
}
```

1. `type: 0` 为脚本，`status: 1` 表示暂停自动调度，`concurrent: 1` 表示禁止并发。表达式有六段，从秒开始，启用后在每个能被 5 整除的分钟第 0 秒触发。
2. 在 `/admin/cron/list` 中按名称查出任务 ID。例如 ID 为 `101`，向 `/admin/cron/run` 提交 `{"id":101}` 手动运行一次。暂停中的任务允许手动运行。
3. 用 `/admin/cron/log` 提交 `{"id":101,"page":1,"page_size":20}` 查询日志。提交成功代表已入队，日志应依次出现开始、`task-ok` 和执行成功。只看到入队成功时，检查 [任务消费者](../../sinking-admin/server/app/service/task/queue.go) 与 [队列](util/queue/README.md)。

系统还会注册三个本地方法。管理员和用户的过期会话默认每分钟清理，未支付订单默认每小时清理。已有任务的周期和开关由数据库保留。更多表达式见 [定时调度工具](util/cron/README.md)。

## 创建本地存储通道和上传场景

通道决定文件存到哪里，场景决定谁能上传、允许哪些扩展名和最大文件大小。可以在后台[存储管理页](../../sinking-admin/web/src/pages/admin/storage/index.tsx)先打开「通道管理」，再打开「场景管理」。下文用[对应接口](../../sinking-admin/web/src/service/admin/storage.ts)创建一个登录后可上传 PNG 头像的场景。

页面标识是 `admin.system.storage`。例如「通道管理」列表的控件标识是 `admin.system.storage.channel:list`，绑定的接口权限是 `admin:storage:channel:list`。向 `/enum` 提交 `{"name":"storage.channel,storage.scene,storage.file"}` 可以查询[通道、场景和文件枚举](../../sinking-admin/server/app/enum/enum.go)。

| 通道 | `type` | `config` 中的配置 |
| --- | --- | --- |
| 阿里云 OSS | `0` | `endpoint`、`bucket`、`access_key_id`、`access_key_secret`、`domain`、`path` |
| 本地存储 | `1` | `path` 填写 `data/storage/` 下的相对子目录，例如 `uploads`，无需填写域名或云端凭据 |

**1. 创建本地通道。** 准备有相应[接口权限](routes.md#adminstoragechannel)的管理员令牌 `ADMIN_TOKEN`。创建和修改时，`config` 都传 JSON 字符串。下面的 `path` 对应服务工作目录下的 `data/storage/uploads/`。目录名可以用 `/` 分层，不能填写绝对路径、`..` 或以点开头的目录名。请确保运行账号可读写该目录，多实例部署时需要[共享存储目录](operations.md#多实例共享本地文件)。

```bash
BASE=http://127.0.0.1:1000
curl -fsS -H "token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"本地图片","type":1,"status":0,"config":"{\"path\":\"uploads\"}"}' \
  "$BASE/admin/storage/channel/create"

curl -fsS -H "token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"本地图片","page":1,"page_size":20}' \
  "$BASE/admin/storage/channel/list"
```

确认创建响应的 `code` 为 `200`，在列表的 `data.list` 中找到「本地图片」并记下 `id`。通道创建后类型固定。尚无文件时，可向 `/admin/storage/channel/update` 提交 `{"id":7,"config":"{\"path\":\"images\"}"}` 修改目录。已有文件的本地通道禁止修改目录。

**2. 绑定上传场景。** 把下面的 `channel_id` 换成上一步查到的通道 ID。通道和场景都用 `status: 0` 启用。`login: 0` 要求登录，`login: 1` 允许匿名上传。`max_size` 单位为 KB，`2048` 对应 2 MiB，`0` 表示场景不限大小。

```bash
curl -fsS -H "token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"头像","channel_id":7,"login":0,"allow_ext":"png","max_size":2048,"status":0}' \
  "$BASE/admin/storage/scene/create"

curl -fsS -H "token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"头像","page":1,"page_size":20}' \
  "$BASE/admin/storage/scene/list"
```

找到「头像」对应的 `id`。下面上传时的 `SCENE_ID` 就填这个场景 ID。切换到 OSS 通道时，创建绑定该通道的新场景即可，上传请求格式相同。

## 在指定场景上传文件

[上传入口](../../sinking-admin/server/app/http/controller/storage/upload/upload.go)先检查 `scene_id` 对应的场景是否存在且已启用。公开场景（`login: 1`）跳过登录校验，所有上传步骤都可以省略 `token` 和 `is_admin`。通道状态、扩展名和文件大小限制仍然生效。

需要登录的场景（`login: 0`）每次请求都要在 `token` 请求头中携带有效的[登录令牌](api.md#3-登录和三种令牌)。默认使用前台用户身份。后台管理员上传时使用管理员令牌，并在 multipart 表单中加 `is_admin=true`。

| 需要登录的场景 | 校验内容 |
| --- | --- |
| 普通上传 `simple`、分片初始化 `init`、合并 `finish` | 校验 JWT，按 `is_admin` 核对[用户会话](../../sinking-admin/server/app/service/user/session.go)或[管理员会话](../../sinking-admin/server/app/service/admin/session.go)，确认会话属于该账户且账户已启用 |
| 上传分片 `upload`、查询进度 `status` | 仅在本地[校验 JWT](../../sinking-admin/server/app/util/context/user.go)，不重复查询会话和账户状态 |

> [!IMPORTANT]
> 注销后，旧令牌无法通过 `simple`、`init` 或 `finish` 的会话校验。在 [JWT 有效期](util/jwt/README.md)内，已有任务的 `upload` 和 `status` 仍可通过登录校验。合并前请重新登录并换用新令牌。

**普通上传。** 使用[上一步创建的场景](#创建本地存储通道和上传场景)，在当前目录准备一张不超过 2 MiB 的 `avatar.png`，把前台登录令牌保存到 `USER_TOKEN`。示例用 `jq` 提取预览路径，用 `cmp` 比对文件内容。

```bash
BASE=http://127.0.0.1:1000
SCENE_ID=12
PREVIEW=$(curl -fsS -H "token: $USER_TOKEN" \
  -F "scene_id=$SCENE_ID" -F 'file=@./avatar.png' \
  "$BASE/storage/upload/simple" |
  jq -er 'if .code == 200 then .data else error(.message) end') &&
  curl -fsSL "$BASE$PREVIEW" -o ./avatar-preview.png &&
  cmp ./avatar.png ./avatar-preview.png
```

成功时 `data` 是形如 `/storage/preview/:scene_id/:hash` 的相对地址，直接拼接 API 地址即可。`cmp` 没有输出且退出码为 0 表示内容一致。

后台管理员在同一场景上传，沿用上面的 `BASE` 和 `SCENE_ID`。

```bash
curl -fsS -H "token: $ADMIN_TOKEN" \
  -F "scene_id=$SCENE_ID" -F 'is_admin=true' -F 'file=@./avatar.png' \
  "$BASE/storage/upload/simple"
```

**分片上传。** 向 `/storage/upload/chunk` 提交 multipart 表单。每一步都包含 `scene_id`、`step` 和完整文件的 32 位 MD5 字符串 `hash`。后台可以在每一步都传 `is_admin=true`，服务端在 `init` 和 `finish` 时用它选择要校验的会话。先确认所选场景允许该类型和大小的文件。

| `step` | 用途 | 关键字段 |
| --- | --- | --- |
| `init` | 准备分片上传 | `name`、`total_size`，可选 `chunk_size`，大小均以字节计 |
| `upload` | 发送一个分片 | `upload_id`、从 1 开始的 `part_number`、`file` |
| `status` | 恢复进度，查看 `uploaded_parts` 和 `committed_bytes` | `upload_id` |
| `finish` | 合并文件，读取 `data.url` | `upload_id`、`name` |

若 `init` 直接返回 `data.done: true`，说明场景中已有该文件，读取 `data.url` 即可。否则保存 `data.upload_id`，续传时先用 `status` 查询已上传的分片，补齐后再调用 `finish`。

例如，管理员续传时把初始化时的文件哈希、任务 ID 和原文件名分别保存到 `FILE_HASH`、`UPLOAD_ID` 和 `FILE_NAME`。先查询进度，确认所有分片齐全后再单独执行第二条命令。

```bash
curl -fsS -H "token: $ADMIN_TOKEN" \
  -F "scene_id=$SCENE_ID" -F 'is_admin=true' -F 'step=status' \
  -F "hash=$FILE_HASH" -F "upload_id=$UPLOAD_ID" \
  "$BASE/storage/upload/chunk"
```

```bash
curl -fsS -H "token: $ADMIN_TOKEN" \
  -F "scene_id=$SCENE_ID" -F 'is_admin=true' -F 'step=finish' \
  -F "hash=$FILE_HASH" -F "upload_id=$UPLOAD_ID" --form-string "name=$FILE_NAME" \
  "$BASE/storage/upload/chunk"
```

字段的完整约束见 [分片控制器](../../sinking-admin/server/app/http/controller/storage/upload/chunk.go)。前端的分片计算、续传和进度示例见 [上传组件](../../sinking-admin/web/src/components/upload/index.tsx)。

清理测试数据时，先在 `/admin/storage/file/list` 核对文件 ID。`/admin/storage/file/delete` 默认只删记录，提交 `{"ids":[15],"clear":true}` 会同时请求清理存储中的文件。场景下没有文件后可以删除场景，通道不再被场景和文件引用后可以删除通道。

## 核对支付与回调

先检查后台网站设置中的外部 API 地址以及支付通道状态。下表以通道 ID `8` 和演示域名说明路径拼接规则，第三方平台需要能访问实际 API 地址。

| 场景 | 示例 |
| --- | --- |
| 支付异步通知 | `https://api.example.com/callback/pay/8/notify` |
| 支付页面同步返回 | `https://api.example.com/callback/pay/8/return` |
| 实名认证回调 | `https://api.example.com/callback/certificate` |

1. 前台读取 `/pay/config` 确认可用方式和充值范围。后台 `/admin/pay/config` 可用 `{"action":"get"}` 查询配置。
2. 在已配置的测试通道中，前台通过 `/user/pay/balance/recharge` 提交金额和方式。例如 `{"money":10,"type":"alipay"}` 会创建真实的待支付订单，返回订单 ID。
3. `/pay/submit` 接收订单 ID，例如 `{"id":123}`。由客户端打开实际返回的支付链接。异步通知由支付平台发送，页面跳转后通过 `/user/pay/order/list` 核对订单状态。
4. 通过 `/user/pay/balance/info` 与 `/user/pay/balance/log` 核对最终入账。后台可按订单查看日志。充值使用订单 ID 作为明细 ID，余额、明细和到账状态在同一事务中提交。

通道选择、通知处理与验签职责见 [网关服务](../../sinking-admin/server/app/service/pay/gateway.go)、[支付工具](util/pay/README.md) 和 [回调控制器](../../sinking-admin/server/app/http/controller/callback/pay.go)。正式交易前请用通道允许的测试方式验证正常通知、重复通知和异常重试。
