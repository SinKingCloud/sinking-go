package auth

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Logout 登陆注销
func Logout(c *context.Context) {
	var form struct {
		IsAdmin bool `json:"is_admin" default:"false" label:"用户标识"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u, err := c.GetJwtUserInfo()
	if err != nil {
		c.Error(err.Error())
		return
	}
	logout := service.User.Logout
	if form.IsAdmin {
		logout = service.Admin.Logout
	}
	if err = logout(u.Token); err != nil {
		c.Error(err.Error())
		return
	}
	if form.IsAdmin {
		_ = service.Admin.CreateLog(u.Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventLogin, "管理员退出登录", "管理员退出登录")
	}
	c.Success("注销登录成功")
}
