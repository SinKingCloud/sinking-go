package person

import (
	"server/app/enum/user_log_type"
	repositoryUser "server/app/repository/user"
	"server/app/service"
	"server/app/util/context"
	"server/app/util/str"
)

// Password 修改密码
func Password(c *context.Context) {
	var form struct {
		Password string `json:"password" default:"" validate:"required,min=6,max=20" label:"新密码"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	if !service.Verify.CheckVerifyStatus(u.IsAdmin, u.Id) {
		c.Error("请先完成安全验证")
		return
	}
	password := str.NewStringTool(form.Password).GetPassword()
	if password == "" {
		c.Error("修改密码失败")
		return
	}
	if err := updateUser(c, &repositoryUser.UpdateUser{
		Password: &password,
	}); err == nil {
		createLog(c, user_log_type.EventEdit, "修改账户密码", "修改账户密码")
		c.Success("修改密码成功")
	} else {
		c.Error("修改密码失败")
	}
}
