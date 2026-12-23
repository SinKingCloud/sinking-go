package person

import (
	"server/app/enum/user_log_type"
	"server/app/util/context"
	"server/app/util/str"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Info 账户详情
func Info(c *context.Context) {
	info := c.GetUserInfo()
	s := info.Session
	data := sinking_web.H{
		"id":        info.Id,
		"avatar":    info.Avatar,
		"nick_name": info.NickName,
		"account":   info.Account,
		"phone":     str.NewStringTool(info.Phone).Show(3, 4, "*"),
		"email":     str.NewStringTool(info.Email).Show(3, 8, "*"),
		"password":  info.HasPassword,
		"session": sinking_web.H{
			"device":      s.Device,
			"ip":          s.Ip,
			"location":    s.Location,
			"login_time":  s.CreateTime.String(),
			"expire_time": s.ExpireTime.String(),
		},
	}
	if !info.IsAdmin {
		data["real_auth"] = info.RealAuth
	}
	createLog(c, user_log_type.EventShow, "查看账户信息", "查看账户信息")
	c.SuccessWithData("获取用户信息成功", data)
}
