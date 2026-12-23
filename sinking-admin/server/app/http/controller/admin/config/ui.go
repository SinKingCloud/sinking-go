package config

import (
	"server/app/constant"
	"server/app/util/context"
)

// Ui 界面配置
func Ui(c *context.Context) {
	config(c, constant.UiGroup, "界面配置", []string{
		constant.UiUserLayout,
		constant.UiUserWaterMark,
		constant.UiUserTheme,
		constant.UiUserCompact,
		constant.UiUserColor,
		constant.UiUserRadius,
		constant.UiAdminLayout,
		constant.UiAdminWaterMark,
		constant.UiAdminTheme,
		constant.UiAdminCompact,
		constant.UiAdminColor,
		constant.UiAdminRadius,
	})
}
