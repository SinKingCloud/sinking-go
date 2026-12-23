package person

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
	"server/app/util/str"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Verify 安全验证
func Verify(c *context.Context) {
	var form struct {
		Action   string `json:"action" default:"" validate:"omitempty,oneof=get info verify" label:"步骤"`
		Type     string `json:"type" default:"phone" validate:"omitempty,oneof=mail phone password" label:"验证方式"`
		Code     string `json:"code" default:"" validate:"omitempty,numeric,len=6" label:"验证码"`
		Password string `json:"password" default:"" validate:"omitempty,min=6,max=20" label:"登录密码"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	if form.Action != "verify" {
		if (u.IsAdmin && form.Action == "info") || (!u.IsAdmin && form.Action == "get") {
			c.Error("步骤参数错误")
			return
		}
		data := sinking_web.H{
			"status": service.Verify.CheckVerifyStatus(u.IsAdmin, u.Id),
		}
		if u.Phone != "" {
			data["phone"] = str.NewStringTool(u.Phone).Show(3, 4, "*")
		}
		if u.Email != "" {
			data["mail"] = str.NewStringTool(u.Email).Show(3, 8, "*")
		}
		if u.Phone == "" && u.Email == "" && u.HasPassword {
			data["password"] = true
		}
		createLog(c, user_log_type.EventShow, "查看账户安全验证方式", "查看账户安全验证方式")
		c.SuccessWithData("获取验证方式成功", data)
		return
	}
	minute, err := service.Verify.VerifyAccount(u.IsAdmin, u.Id, form.Type, form.Code, form.Password)
	if err != nil {
		c.Error(err.Error())
		return
	}
	createLog(c, user_log_type.EventEdit, "完成账户安全验证", "完成账户安全验证")
	c.Success(fmt.Sprintf("验证成功,此次验证%d分钟内有效", minute))
}
