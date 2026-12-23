package message

import (
	"server/app/service"
	"server/app/util/context"
)

// Info 消息详情
func Info(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"required,gt=0" label:"消息ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	data, err := service.User.GetMessageInfo(u.Id, form.Id)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("获取数据成功", data)
}
