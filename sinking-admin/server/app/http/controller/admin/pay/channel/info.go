package channel

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Info 详情数据
func Info(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"numeric,min=1" label:"记录ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	info, err := service.Pay.FindChannelById(form.Id, false)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看支付通道", fmt.Sprintf("查看支付通道[%d]", form.Id))
	c.SuccessWithData("获取数据成功", info)
}
