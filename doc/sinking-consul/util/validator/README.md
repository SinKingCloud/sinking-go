# validator 结构体字段校验

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/validator)

从 `server/app/util/validator` 导入。在业务服务或队列消费者中，先把输入解码到结构体，再调用 `validator.Check`。HTTP 控制器若还需要绑定请求参数，可直接用 [context](../context/README.md) 的 `ValidatorJson` 等方法，它们也调用本包。

## 校验一个创建请求

```go
package example

import (
	"errors"
	"strings"

	"server/app/util/validator"
)

type CreateTask struct {
	Name  string `json:"name" validate:"required,max=100" label:"任务名称"`
	Retry int    `json:"retry" validate:"min=0,max=10" label:"重试次数"`
	Email string `json:"email" validate:"omitempty,email" label:"通知邮箱"`
}

func ValidateTask(input *CreateTask) error {
	if input == nil {
		return errors.New("缺少任务参数")
	}
	input.Name = strings.TrimSpace(input.Name)
	if ok, message := validator.Check(input); !ok {
		return errors.New(message)
	}
	return nil
}
```

上例允许重试次数为 0，也允许不填写邮箱。任务名称先去除首尾空白，因为 `required` 只判断字符串是否为空。传入空白名称和格式错误的邮箱时，第一次只会收到任务名称的错误。修正后重新调用才会得到邮箱错误。

## 参数、标签和返回值

`Check(obj interface{}) (bool, string)` 接受结构体或非 nil 的结构体指针。首次调用时通过 `sync.Once` 创建 `go-playground/validator/v10` 校验器，注册中文翻译，后续复用，无需启动配置。

| 标签 | 在本包中的作用 |
| --- | --- |
| `validate` | 逗号分隔的规则。数值字段的 `required` 会拒绝 0。`omitempty` 遇到零值时跳过后续规则 |
| `label` | 错误消息中显示的字段名。未指定时用 Go 字段名，不自动改用 JSON 键名 |
| `json`、`default` | 供解码、绑定层读取，`Check` 不会解析请求或填充默认值 |

成功时返回 `true, ""`。字段校验失败时返回 `false` 和第一条翻译后的提示，不提供字段错误列表或底层 error。若要区分“未提供”和“明确传入 0”，可把数值字段定义为 `*int`，配合 `required,min=0` 判断是否提供及其值域。

## 使用边界

- 先判断输入类型和指针是否有效。当前实现忽略 `InvalidValidationError`，`Check(nil)`、非结构体或值为 nil 的结构体指针可能得到 `true, ""`，不能据此认定参数有效。
- 校验规则应静态写在结构体上。未知规则可能触发底层 panic。新增字段时测试缺失值、零值和越界值。
- `Check` 不访问数据库。名称是否重复、用户能否操作某条记录仍由业务层判断。

源码见 [validator.go](../../../../sinking-consul/server/app/util/validator/validator.go)。HTTP 调用处见 [context/validator.go](../../../../sinking-consul/server/app/util/context/validator.go)。
