package master

import (
	"server/app/enum/user_log_type"
	"server/app/http/controller/person"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Session 会话列表
func Session(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"required,min=1" label:"用户ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := person.SelectSession(c, true, form.Id, "")
	if data == nil {
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看管理员会话", "查看管理员["+strconv.FormatInt(form.Id, 10)+"]会话列表")
	c.SuccessWithData("获取数据成功", data)
}
