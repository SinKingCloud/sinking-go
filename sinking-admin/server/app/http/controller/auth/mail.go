package auth

import (
	"server/app/http/middleware"
	"server/app/service"
	"server/app/util/context"
)

// Mail 发送邮箱验证码
func Mail(c *context.Context) {
	var form struct {
		Mail     string `json:"mail" default:"" validate:"omitempty,email" label:"邮箱"`
		IsAdmin  bool   `json:"is_admin" default:"false" label:"用户标识"`
		Token    string `json:"token" default:"" validate:"required,len=16" label:"验证码标识"`
		CaptchaX int    `json:"captcha_x" default:"" validate:"required,numeric,min=0,max=999" label:"验证码X坐标"`
		CaptchaY int    `json:"captcha_y" default:"" validate:"required,numeric,min=0,max=999" label:"验证码Y坐标"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if !service.Verify.CheckCaptcha(form.Token, form.CaptchaX, form.CaptchaY) {
		c.Error("滑块验证失败请重试")
		return
	}
	if form.Mail == "" {
		u, err := middleware.GetLoginUser(c, form.IsAdmin)
		if err != nil {
			c.Error(err.Error())
			return
		}
		form.Mail = u.Email
		if form.Mail == "" {
			c.Error("获取绑定邮箱失败")
			return
		}
	}
	if service.Verify.SendMail(form.Mail) {
		c.Success("验证码已发送")
	} else {
		c.Error("验证码发送失败")
	}
}
