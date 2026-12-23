package middleware

import (
	"errors"

	"server/app/enum/real_auth_status"
	"server/app/enum/user_status"
	"server/app/service"
	"server/app/util/context"
)

// CheckLogin 按入口校验会话及账户状态
func CheckLogin(isAdmin bool) func(*context.Context) {
	return func(c *context.Context) {
		u, err := GetLoginUser(c, isAdmin)
		if err != nil {
			c.NotLogin(err.Error())
			c.Abort()
			return
		}
		c.SetUserInfo(u)
		c.Next()
	}
}

// GetLoginUser 从已校验的会话加载本次请求的账户资料。
func GetLoginUser(c *context.Context, isAdmin bool) (*context.UserInfo, error) {
	expired := errors.New("登陆超时,请重新登陆")
	u, err := c.GetJwtUserInfo()
	if err != nil {
		return nil, expired
	}
	getSessionInfo := service.User.GetSessionInfo
	if isAdmin {
		getSessionInfo = service.Admin.GetSessionInfo
	}
	session := getSessionInfo(u.Token)
	if session == nil || session.UserId != u.Id {
		return nil, expired
	}
	info := &context.UserInfo{Id: u.Id, IsAdmin: isAdmin, Session: session}
	var status int
	if isAdmin {
		user, err := service.Admin.GetInfo(u.Id, false)
		if err != nil || user == nil || user.Id != u.Id {
			return nil, expired
		}
		info.Account, info.NickName, info.Avatar = user.Account, user.NickName, user.Avatar
		info.Phone, info.Email, info.HasPassword = user.Phone, user.Email, user.Password != ""
		status = user.Status
	} else {
		user, err := service.User.GetInfo(u.Id, false)
		if err != nil || user == nil || user.Id != u.Id {
			return nil, expired
		}
		info.Account, info.NickName, info.Avatar = user.Account, user.NickName, user.Avatar
		info.Phone, info.Email, info.HasPassword = user.Phone, user.Email, user.Password != ""
		info.RealAuth = user.RealAuthStatus == real_auth_status.Authed
		status = user.Status
	}
	if status != user_status.Enable {
		return nil, errors.New("该账户已被封禁,如有问题请咨询官方客服")
	}
	return info, nil
}
