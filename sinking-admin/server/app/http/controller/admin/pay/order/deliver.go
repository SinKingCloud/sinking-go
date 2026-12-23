package order

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Deliver 订单发货
func Deliver(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"numeric,min=1" label:"记录ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.Pay.DeliverOrder(form.Id, c.GetUserInfo().Id)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, "系统订单发货", fmt.Sprintf("发货订单[%d]", form.Id))
	c.Success("订单发货成功")
}
