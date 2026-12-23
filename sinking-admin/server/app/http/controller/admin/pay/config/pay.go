package config

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	servicePay "server/app/service/pay"
	"server/app/util/context"
)

// Pay 获取或更新支付配置
func Pay(c *context.Context) {
	var form struct {
		Action string `json:"action" default:"get" validate:"required,oneof=get set" label:"操作类型"`
		Data   *struct {
			Min     float64 `json:"min" default:"0" validate:"min=0" label:"最小充值金额"`
			Max     float64 `json:"max" default:"0" validate:"min=0" label:"最大充值金额"`
			Balance int64   `json:"balance" default:"0" validate:"min=0" label:"余额支付通道"`
			Alipay  int64   `json:"alipay" default:"0" validate:"min=0" label:"支付宝支付通道"`
			Wxpay   int64   `json:"wxpay" default:"0" validate:"min=0" label:"微信支付通道"`
			Expire  int64   `json:"expire" default:"0" validate:"min=0" label:"订单有效期"`
		} `json:"data" label:"配置数据"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Action == "set" {
		if form.Data == nil {
			c.Error("配置数据不能为空")
			return
		}
		err := service.Pay.SetConfig(&servicePay.Config{
			Min:     form.Data.Min,
			Max:     form.Data.Max,
			Balance: form.Data.Balance,
			Alipay:  form.Data.Alipay,
			Wxpay:   form.Data.Wxpay,
			Expire:  form.Data.Expire,
		})
		if err != nil {
			c.Error(err.Error())
			return
		}
		_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, "修改支付配置", "修改支付配置")
		c.Success("更新配置成功")
		return
	}
	data := service.Pay.GetConfig(false)
	if data == nil {
		c.Error("获取支付配置失败")
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看支付配置", "查看支付配置")
	c.SuccessWithData("获取数据成功", data)
}
