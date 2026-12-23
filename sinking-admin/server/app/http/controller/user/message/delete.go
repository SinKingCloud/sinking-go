package message

import (
	"server/app/service"
	"server/app/util/context"
)

// Delete 删除消息
func Delete(c *context.Context) {
	var form struct {
		Ids []int64 `json:"ids" default:"" validate:"required,min=1,max=1000,unique" label:"消息ID列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	if err := service.User.DeleteMessages(u.Id, form.Ids); err != nil {
		c.Error(err.Error())
		return
	}
	c.Success("删除数据成功")
}
