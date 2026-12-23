package config

import (
	"server/app/constant"
	"server/app/util/context"
)

// Aliyun 阿里云配置
func Aliyun(c *context.Context) {
	config(c, constant.AliGroup, "阿里云配置", []string{
		constant.AliKey,
		constant.AliSecret,
		constant.AliSmsSign,
		constant.AliSmsTemplate,
		constant.AliSmsVar,
		constant.AliMailAccount,
		constant.AliFaceScene,
		constant.AliFaceDomain,
	})
}
