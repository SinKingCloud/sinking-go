package message

import (
	"server/app/service"
	"server/app/util/context"
)

// Read 消息已读
func Read(c *context.Context) {
	var form struct {
		Ids []int64 `json:"ids" default:"" validate:"omitempty,min=1,max=1000,unique" label:"消息ID列表"`
		All bool    `json:"all" default:"false" label:"是否全部已读"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if len(form.Ids) == 0 && !form.All {
		c.Error("参数不能为空")
		return
	}
	u := c.GetUserInfo()
	if form.All {
		if err := service.User.ReadAllMessages(u.Id); err != nil {
			c.Error(err.Error())
			return
		}
		c.Success("操作成功")
		return
	}
	if err := service.User.ReadMessage(u.Id, form.Ids); err != nil {
		c.Error(err.Error())
		return
	}
	c.Success("操作成功")
}
