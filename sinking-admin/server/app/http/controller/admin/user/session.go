package user

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/http/controller/person"
	"server/app/service"
	"server/app/util/context"
)

// Session 用户会话
func Session(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"required,min=1" label:"用户ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := person.SelectSession(c, false, form.Id, "")
	if data == nil {
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看用户会话", fmt.Sprintf("查看用户[%d]的会话列表", form.Id))
	c.SuccessWithData("获取数据成功", data)
}
