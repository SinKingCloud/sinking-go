package auth

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
	"server/app/util/jwt"
)

// Login 账号登录
func Login(c *context.Context) {
	var form struct {
		Account  string `json:"account" default:"" validate:"required" label:"账号"`
		Password string `json:"password" default:"" validate:"omitempty,min=6,max=20" label:"密码"`
		Code     string `json:"code" default:"" validate:"omitempty,numeric,len=6" label:"验证码"`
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
		c.Error("验证码验证失败请重试")
		return
	}
	login := service.User.Login
	if form.IsAdmin {
		login = service.Admin.Login
	}
	token, err := login(form.Account, form.Password, form.Code, c.Request.UserAgent(), c.GetRequestIp())
	if err != nil {
		c.Error(err.Error())
		return
	}
	if form.IsAdmin {
		if claims := jwt.CheckToken(token); claims != nil && claims.User != nil && claims.User.Id > 0 {
			_ = service.Admin.CreateLog(claims.User.Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventLogin, "管理员登录", "管理员登录")
		}
	}
	c.SuccessWithData("登录成功", token)
}
