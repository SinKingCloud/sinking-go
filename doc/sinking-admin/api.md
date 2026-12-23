# HTTP 调用与实时消息

[Admin 目录](README.md) · [全部 116 条路由](routes.md) · [业务示例](workflows.md)

示例假设已有可访问的 Admin 实例。普通接口用 JSON，上传使用 multipart 表单，WebSocket 需要一次 HTTP 升级。浏览器里的 `/#/admin/login` 是页面地址，提交登录请求的地址为 `/auth/login`。

## 1. 先读公开数据

```bash
BASE=http://127.0.0.1:1000
curl -fsS "$BASE/info"
curl -fsS -H 'Content-Type: application/json' \
  -d '{"name":"cron.task,pay.order"}' "$BASE/enum"
```

第一个接口返回站点标题、名称、API 地址、Logo 以及前后台 UI 配置。第二个接口按逗号分隔的 `模块.名称` 一次返回多组枚举，页面可用它把数值显示成中文。以下是响应中 `data["cron.task"]` 的示例。

```json
{
  "types": {"0": "系统脚本", "1": "调用方法"},
  "status": {"0": "运行", "1": "暂停"},
  "concurrents": {"0": "允许", "1": "禁止"}
}
```

可以将 `name` 改成 `pay.channel,pay.pay,pay.balance_log` 查询通道、付款方式与余额明细类型。所有名称都在 [enum.go](../../sinking-admin/server/app/enum/enum.go) 的 `enum.Data` 中定义。请求多个名称时只返回匹配的项。如果没有匹配的名称，接口会提示“枚举类型不存在”。

## 2. 读懂统一响应

[响应工具](../../sinking-admin/server/app/util/context/response.go) 将普通业务结果包装为 `code`、`message`、`data` 和 `request_id`。即使 HTTP 返回 200，也需要检查 JSON 中的 `code`。文件预览和支付回执等直接输出内容的接口另有格式。

| 业务码 | 含义 | 客户端怎么处理 |
| --- | --- | --- |
| `200` | 成功 | 按接口约定读取 `data`，可能是字符串、数组或对象 |
| `403` | 未登录或会话无效 | 回到对应身份的登录页 |
| `401` | 用户已登录，但无权限 | 核对角色、菜单控件和接口权限 |
| `500` | 业务处理失败 | 查看 `message`，记录 `request_id` 供排查 |

用匿名请求验证登录拦截。预期响应的业务码为 `403`。

```bash
curl -fsS -H 'Content-Type: application/json' \
  -d '{"page":1,"page_size":10}' "$BASE/admin/cron/list"
```

## 3. 登录和三种令牌

| 值 | 怎么取得 | 放在哪里 |
| --- | --- | --- |
| 滑块标识 | 前端为一次验证生成长度为 16 的字符串 | `/auth/captcha` 和后续验证请求的 JSON 字段 `token` |
| 登录令牌 | 完成登录后从 `/auth/login` 返回的 `data` 取得 | 后续业务请求的 `token` 请求头，直接放原始值 |
| WebSocket 凭证 | 前台用户用有效登录会话请求 `/auth/socket` | 建立连接时作为 WebSocket 子协议，仅用一次 |

**接入登录页时**，建议对照 [后台登录组件](../../sinking-admin/web/src/pages/admin/login.tsx)、[登录控制器](../../sinking-admin/server/app/http/controller/auth/login.go) 和 [滑块服务](../../sinking-admin/server/app/service/verify/captcha.go)。

1. 向 `/auth/captcha` 提交滑块标识。返回的 `image_base64` 和 `tile_base64` 是底图和滑块，`width`、`height` 等字段用于还原界面。
2. 用户完成滑动后，将此次验证的标识和实际坐标 `captcha_x`、`captcha_y` 与账号一起提交给 `/auth/login`。`is_admin` 为 `true` 表示后台管理员，为 `false` 表示前台用户。
3. 账号密码登录使用 `account` 和 `password`。验证码登录使用 `account` 和六位字符串 `code`。发送验证码的入口分别是 `/auth/sms` 和 `/auth/mail`，需要先配置可用通道。登录和发送验证码分别完成各自的滑块验证。
4. 成功后使用登录令牌调用对应的 `/admin` 或 `/user` 接口。退出时请求 `/auth/logout`，请求体传入与登录时一致的 `is_admin`，服务端清除对应会话。

`/storage/upload/simple` 和 `/storage/upload/chunk` 按场景决定是否需要登录。需要登录时，前台使用用户令牌，后台使用管理员令牌并在 multipart 表单中传 `is_admin=true`。不同上传步骤对会话的要求见[上传示例和注销后的行为](workflows.md#在指定场景上传文件)。

例如为当前页面申请一张新的滑块图。以下请求会返回较长的图片数据，只打印尺寸与字段名，供联调时核对。

```bash
curl -fsS -H 'Content-Type: application/json' \
  -d "{\"token\":\"$(openssl rand -hex 8)\"}" "$BASE/auth/captcha" |
  python3 -c 'import json, sys; d=json.load(sys.stdin)["data"]; print(d["width"], d["height"], sorted(d))'
```

## 4. 获取分页数据

以下举例使用当前应用通过正常登录取得的管理员令牌，假定调用环境已提供 `ADMIN_TOKEN`。请在自己的开发环境使用，避免将真实令牌写进文档、脚本或日志。

```bash
curl -fsS -H "token: $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"page":1,"page_size":10,"order_by_field":"id","order_by_type":"desc"}' \
  "$BASE/admin/cron/list"
```

| 用法 | 请求 | 读取响应中的 `data` |
| --- | --- | --- |
| 普通分页 | `page` 从 1 开始 | `page`、`page_size`、`total` 和 `list` |
| 游标首批 | `page` 为 0，或省略 `page` | `list`、`has_more` 和下一批的游标 |
| 游标下一批 | 继续使用 `page: 0`，传入上次的 `next_cursor_id` 作为 `cursor_id`，有 `next_cursor_last_id` 时一并传给 `cursor_last_id` | `has_more` 为 `false` 时结束 |

`page_size` 默认 20，传入非正数或超过 1000 时恢复默认。排序字段以各控制器允许的列表为准。换筛选条件或排序后重新从第一批开始。详见 [分页](util/page/README.md) 和 [通用查询](util/repository/README.md)。

## 5. 从前台用户页面连接 WebSocket

下面的函数适用于前端业务代码。参数 `userToken` 来自当前前台用户正常登录后的响应。示例假设页面和后端同源，独立开发时将两个 URL 的来源都换成实际网关。

```javascript
async function connectNotifications(userToken) {
  const response = await fetch('/auth/socket', {
    headers: {token: userToken}
  })
  const result = await response.json()
  if (result.code !== 200) throw new Error(result.message)

  const url = new URL('/socket', window.location.origin)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  const socket = new WebSocket(url, result.data)
  socket.onopen = () => console.log('消息连接已建立')
  socket.onmessage = event => console.log('收到消息', event.data)
  socket.onclose = event => console.log('连接已关闭', event.code)
  return socket
}
```

[前台会话服务](../../sinking-admin/server/app/service/user/session.go) 校验会话后生成短期凭证。未使用的凭证有效期为 10 分钟，[服务端](../../sinking-admin/server/app/service/socket/server.go) 建立连接时从 Redis 取走它。网络断开后应重新请求凭证，避免复用已消费的值。切换账号时关闭旧连接。

实际页面的重连和消息处理见 [socket.tsx](../../sinking-admin/web/src/utils/socket.tsx)。要理解底层按连接推送和广播的区别，可以单独运行 [WebSocket 示例](../sinking-websocket/push.md)。
