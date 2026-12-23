package person

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Logout 注销会话
func Logout(c *context.Context) {
	var form struct {
		Tokens []string `json:"tokens" default:"" validate:"required,min=1,max=1000,unique" label:"会话token列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	logout := service.User.LogoutByUserIdAndTokens
	if u.IsAdmin {
		logout = service.Admin.LogoutByUserIdAndTokens
	}
	if err := logout(u.Id, form.Tokens); err != nil {
		c.Error(err.Error())
		return
	}
	createLog(c, user_log_type.EventDelete, "注销账户会话", "注销账户会话")
	c.Success("注销会话成功")
}
