package context

import (
	"errors"

	"server/app/constant"
	"server/app/model"
	"server/app/util/jwt"
)

// UserInfo 本次请求已经校验的账户和会话
type UserInfo struct {
	Id          int64
	IsAdmin     bool
	Account     string
	NickName    string
	Avatar      string
	Phone       string
	Email       string
	HasPassword bool
	RealAuth    bool
	Session     *model.UserSession `json:"-"`
}

// SetUserInfo 设置登录网站用户信息
func (c *Context) SetUserInfo(user *UserInfo) {
	c.Set(constant.UserInfo, user)
}

// GetUserInfo 获取登录网站用户信息
func (c *Context) GetUserInfo() *UserInfo {
	value, exists := c.Get(constant.UserInfo)
	if exists {
		return value.(*UserInfo)
	}
	return &UserInfo{}
}

// GetJwtUserInfo 获取当前登录信息
func (c *Context) GetJwtUserInfo() (*jwt.User, error) {
	token := c.Request.Header.Get(constant.JwtTokenName)
	if token == "" {
		return nil, errors.New("您还未登陆,请先登陆账户")
	}
	key := jwt.CheckToken(token)
	if key == nil || key.User == nil || key.User.Id <= 0 || key.User.Token == "" {
		return nil, errors.New("登陆超时,请重新登陆")
	}
	return key.User, nil
}
