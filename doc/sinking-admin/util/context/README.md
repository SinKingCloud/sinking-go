# context HTTP 参数绑定、分页和响应

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/context)

从 `server/app/util/context` 导入。`Context` 嵌入 `*sinking_web.Context`，可直接访问 `Request`、`Writer` 和框架方法。与标准库 `context.Context` 同时使用时建议给本包起别名 `appctx`，向下游传递请求取消信号用 `c.Request.Context()`。

## 注册控制器

```go
package example

import (
	appctx "server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

func Register(engine *sinking_web.Engine) {
	engine.POST("/tasks/preview", appctx.HandleFunc(Preview))
}

func Preview(c *appctx.Context) {
	var input struct {
		Name  string `json:"name" validate:"required,max=100" label:"任务名称"`
		Retry int    `json:"retry" validate:"min=0,max=10" label:"重试次数"`
	}
	if ok, message := c.ValidatorJson(&input); !ok {
		c.Error(message)
		return
	}
	c.SuccessWithData("预览成功", input)
}
```

在 [应用路由](../../../../sinking-admin/server/app/http/route/app.go) 的 `LoadRoutes` 中，调用 `loadStaticRoute(r)` 前用 `example.Register(r)` 注册路由。`HandleFunc` 把接收 `*appctx.Context` 的控制器或中间件适配给 Web 框架。已有 `*sinking_web.Context` 时可用 `appctx.New(c)` 包装，两者共享同一请求。

## 绑定与校验

下表中的方法均返回 `(ok bool, message string)`。绑定时传入非 nil 的结构体指针，成功后读取同一结构体。绑定报错时得到对应来源的失败提示，绑定成功后由 [validator.Check](../validator/README.md) 按 `validate`、`label` 返回第一条校验错误。

| 方法 | 输入来源 | 适用场景 |
| --- | --- | --- |
| `Validator(&input)` | 不绑定，只校验现有数据 | 手动解码或规范化后再检查 |
| `ValidatorJson(&input)` | `BindJson`，JSON 正文 | 仅接受 JSON，错误的 JSON 会返回绑定失败 |
| `ValidatorPost(&input)` | `BindForm`，表单字段 | URL 编码表单，文件上传使用框架文件接口 |
| `ValidatorGet(&input)` | `BindQuery`，URL 查询参数 | GET 筛选条件 |
| `ValidatorPath(&input)` | `BindParam`，路径参数 | 获取路由中的资源 ID |
| `ValidatorAll(&input)` | `BindAll`，按路径、查询参数、表单、JSON 的顺序尝试绑定 | 允许多种来源的列表查询 |

当前框架在路径、查询、表单绑定时按 `json` 标签名查找字段，可用 `default:"20"` 指定默认值。直接 `ValidatorJson` 走 JSON 反序列化，不负责填充 `default`。`BindAll` 中后绑定的同名值可能覆盖先前的值，而且各来源的绑定错误会被忽略。单字段字符串转数字失败也可能保留原值。需要严格识别格式错误时选专用入口，必要时先绑定为字符串再显式转换。

## 分页和排序白名单

`ValidatePage(defaultField, defaultType, cursorAllowField string, pageAllowFields ...string) *page.Query` 通过 `BindAll` 读取分页参数，不返回 error。可参考 [用户消息列表控制器](../../../../sinking-admin/server/app/http/controller/user/message/list.go)，先构建分页对象，再单独绑定筛选条件，最后将二者传给服务层。

以用户消息列表使用的 `c.ValidatePage("id", "desc", "id,create_time,update_time", "id,status,read_time,create_time,update_time")` 为例。

- `page > 0` 使用页码分页，允许按 `id`、`status`、`read_time`、`create_time` 或 `update_time` 排序。`page` 缺省、为 0 或负数则使用游标，只允许 `id`、`create_time` 或 `update_time`。
- `page_size` 在 1～1000 之间才生效，越界或缺省回退为 20。若 `BindAll` 本身返回错误，整组回退为游标首批、每批 20 条及默认排序。
- `order_by_field` 不在对应白名单中时回退到 `defaultField`。白名单用逗号或空白分隔，字段区分大小写。未指定页码分页白名单时复用游标白名单。最终使用的白名单为空字符串或 `*` 表示不限制。默认字段不再次校验，务必传入模型上可排序的字段。
- `order_by_type` 接受 `asc` 或 `desc`，统一小写，其他值回退到默认方向。非空且非法的默认方向按 `desc` 处理。默认方向可留空，此时仓储会按降序处理。
- `cursor_id`、`cursor_last_id` 作为字符串透传。下一页如何回传参见 [page](../page/README.md)，字段组合和类型由 [repository.SelectPage](../repository/README.md) 检查。

## 统一响应

下列方法使用 HTTP 200 写入 JSON。响应包含 `code`、`message`、`data`、`request_id`。未传数据或 `data` 为 nil 接口时使用 `{}`。客户端按业务 `code` 判断成功与否。

| 方法 | 业务码 |
| --- | --- |
| `Success(message)`、`SuccessWithData(message, data)` | 200，成功 |
| `Error(message)`、`ErrorWithData(message, data)` | 500，失败 |
| `NotLogin(message)` | 403，未登录 |
| `NotAllow(message)` | 401，无权限 |
| `Return(code int32, message, data interface{})` | 自定义 |

写响应不会自动退出函数。控制器失败后要 `return`，中间件拒绝请求时还要 `c.Abort()`，参见 [CheckLogin](../../../../sinking-admin/server/app/http/middleware/check.go)。

## 请求信息与默认值

- `GetRequestId()` 依次读取上下文和 `Request-ID` 请求头，都为空时生成 ID 并写入上下文。`GetRequestIp()` 依次尝试 `ClientIP(true)`、`ClientIP(false)`，最后回退到 `localhost`。
- `GetJwtUserInfo()` 读取 `token` 请求头，调用 [jwt.CheckToken](../jwt/README.md) 并检查用户 ID 和会话标识。返回值为 `(*jwt.User, error)`。查询会话和账户状态是独立步骤，普通登录路由由中间件执行，[上传接口](../../workflows.md#在指定场景上传文件)按场景和上传步骤决定是否执行。
- `CheckLogin(true)` 检查管理员，`CheckLogin(false)` 检查普通用户。验证通过后，中间件调用 `SetUserInfo(*UserInfo)` 存入账户资料和会话，控制器通过 `GetUserInfo()` 读取。未设置时返回 `&UserInfo{}`，不能用非 nil 判断已登录。`Session` 字段不参与 JSON 序列化。
- `GetStringWithDefault` 只对空串回退。`GetIntWithDefault`、`GetFloatWithDefault` 在解析失败或数值不满足非负条件时回退。`GetBoolWithDefault` 对空串用默认值，非空值只有 `"true"` 和 `"1"` 为真。
- `GetInt64WithDefault` 当前调用 `strconv.ParseInt(value, 64, 10)`，进制参数无效，始终回退。需要十进制 ID 时用 `strconv.ParseInt(value, 10, 64)` 并处理错误。

源码见 [路由适配](../../../../sinking-admin/server/app/util/context/context.go)、[参数与分页](../../../../sinking-admin/server/app/util/context/validator.go)、[响应](../../../../sinking-admin/server/app/util/context/response.go)、[请求信息](../../../../sinking-admin/server/app/util/context/request.go)、[用户信息](../../../../sinking-admin/server/app/util/context/user.go)、[默认值](../../../../sinking-admin/server/app/util/context/default.go)。
