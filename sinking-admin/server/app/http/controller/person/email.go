package person

import (
	"server/app/enum/user_log_type"
	repositoryUser "server/app/repository/user"
	"server/app/service"
	"server/app/util/context"
)

// Email 修改邮箱
func Email(c *context.Context) {
	var form struct {
		Mail string `json:"mail" default:"" validate:"required,email" label:"邮箱"`
		Code string `json:"code" default:"" validate:"required,numeric,len=6" label:"验证码"`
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
	if !service.Verify.CheckMail(form.Mail, form.Code) {
		c.Error("验证码错误")
		return
	}
	if err := updateUser(c, &repositoryUser.UpdateUser{
		Email: &form.Mail,
	}); err == nil {
		createLog(c, user_log_type.EventEdit, "修改账户邮箱", "修改账户邮箱")
		c.Success("修改邮箱成功")
	} else {
		c.Error("修改邮箱失败")
	}
}
