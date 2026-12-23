package auth

import (
	"server/app/http/middleware"
	"server/app/service"
	"server/app/util/context"
)

// Sms 发送短信验证码
func Sms(c *context.Context) {
	var form struct {
		Phone    string `json:"phone" default:"" validate:"omitempty,numeric,len=11" label:"手机号"`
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
	if form.Phone == "" {
		u, err := middleware.GetLoginUser(c, form.IsAdmin)
		if err != nil {
			c.Error(err.Error())
			return
		}
		form.Phone = u.Phone
		if form.Phone == "" {
			c.Error("获取绑定手机号失败")
			return
		}
	}
	if service.Verify.SendSms(form.Phone) {
		c.Success("验证码已发送")
	} else {
		c.Error("验证码发送失败")
	}
}
