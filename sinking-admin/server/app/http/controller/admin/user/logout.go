package user

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Logout 注销会话
func Logout(c *context.Context) {
	var form struct {
		Id     int64    `json:"id" default:"" validate:"required,min=1" label:"用户ID"`
		Tokens []string `json:"tokens" default:"" validate:"required,min=1,max=1000,unique" label:"会话token列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.User.LogoutByUserIdAndTokens(form.Id, form.Tokens)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventLogin, "注销用户会话", fmt.Sprintf("注销用户[%d]的%d个会话", form.Id, len(form.Tokens)))
	c.Success("注销会话成功")
}
