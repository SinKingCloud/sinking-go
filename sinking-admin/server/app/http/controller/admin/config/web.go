package config

import (
	"server/app/constant"
	"server/app/util/context"
)

// Web 网站配置
func Web(c *context.Context) {
	config(c, constant.WebGroup, "网站配置", []string{
		constant.WebUrl,
		constant.WebApi,
		constant.WebName,
		constant.WebTitle,
		constant.WebKeyWords,
		constant.WebDescribe,
		constant.WebContact,
		constant.WebLogo,
	})
}
