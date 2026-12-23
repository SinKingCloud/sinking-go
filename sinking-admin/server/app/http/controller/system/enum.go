package system

import (
	"server/app/enum"
	"server/app/util/context"
	"strings"
)

// Enum 枚举数据
func Enum(c *context.Context) {
	var form struct {
		Name string `json:"name" default:"" validate:"required" label:"枚举名称"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := make(map[string]interface{})
	for _, name := range strings.Split(strings.ToLower(form.Name), ",") {
		name = strings.TrimSpace(name)
		if _, exists := data[name]; exists {
			continue
		}
		if value, ok := enum.Data[name]; ok {
			if fn, dynamic := value.(func() interface{}); dynamic {
				value = fn()
			}
			data[name] = value
		}
	}
	if len(data) == 0 {
		c.Error("枚举类型不存在")
		return
	}
	c.SuccessWithData("获取数据成功", data)
}
