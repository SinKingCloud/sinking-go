package person

import (
	"server/app/enum/log_type"
	"server/app/service"
	"server/app/util/context"
)

// Password 修改密码
func Password(c *context.Context) {
	var form struct {
		Password string `json:"password" default:"" validate:"required" label:"密码"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.Auth.ChangePassword(form.Password)
	if err != nil {
		c.Error(err.Error())
	} else {
		service.Log.Create(c.GetRequestIp(), log_type.EventUpdate, "修改登录信息", "修改登录密码")
		c.Success("修改成功")
	}
}
