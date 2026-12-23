package pay

import (
	"server/app/enum/pay_type"
	"server/app/service"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Config 支付配置
func Config(c *context.Context) {
	config := service.Pay.GetConfig(false)
	if config == nil {
		c.Error("获取支付配置失败")
		return
	}
	c.SuccessWithData("获取数据成功", sinking_web.H{
		"min":            config.Min,
		"max":            config.Max,
		"expire":         config.Expire,
		pay_type.Balance: config.Balance > 0,
		pay_type.Alipay:  config.Alipay > 0,
		pay_type.Wxpay:   config.Wxpay > 0,
	})
}
