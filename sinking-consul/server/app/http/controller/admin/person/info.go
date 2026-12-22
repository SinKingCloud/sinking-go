package person

import (
	"server/app/constant"
	"server/app/service"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Info 个人信息
func Info(c *context.Context) {
	user := c.GetUserInfo()
	c.SuccessWithData("获取成功", sinking_web.H{
		"account":    service.Setting.GetString(constant.AuthAccount),
		"login_ip":   user.LoginIp,
		"login_time": user.LoginTime,
	})
}
