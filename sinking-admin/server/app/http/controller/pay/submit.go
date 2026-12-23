package pay

import (
	"server/app/service"
	"server/app/util/context"
)

// Submit 获取支付链接
func Submit(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"0" validate:"numeric,min=1" label:"订单ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	link, err := service.Pay.Submit(form.Id)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("获取支付信息成功", link)
}
