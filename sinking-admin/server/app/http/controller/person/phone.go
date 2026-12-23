package person

import (
	"server/app/enum/user_log_type"
	repositoryUser "server/app/repository/user"
	"server/app/service"
	"server/app/util/context"
)

// Phone 修改手机
func Phone(c *context.Context) {
	var form struct {
		Phone string `json:"phone" default:"" validate:"required,numeric,len=11" label:"手机号"`
		Code  string `json:"code" default:"" validate:"required,numeric,len=6" label:"验证码"`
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
	if !service.Verify.CheckSms(form.Phone, form.Code) {
		c.Error("验证码错误")
		return
	}
	if err := updateUser(c, &repositoryUser.UpdateUser{
		Phone: &form.Phone,
	}); err == nil {
		createLog(c, user_log_type.EventEdit, "修改账户手机号", "修改账户手机号")
		c.Success("修改手机号成功")
	} else {
		c.Error("修改手机号失败")
	}
}
