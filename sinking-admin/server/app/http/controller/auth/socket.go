package auth

import (
	"server/app/service"
	"server/app/util/context"
)

// Socket 获取socket token
func Socket(c *context.Context) {
	u, err := c.GetJwtUserInfo()
	if err != nil {
		c.Error(err.Error())
		return
	}
	if u.Id <= 0 || u.Token == "" {
		c.Error("获取会话信息失败")
		return
	}
	token, err := service.User.GenSocketToken(u.Token)
	if err != nil {
		c.Error("获取数据失败")
		return
	}
	c.SuccessWithData("获取数据成功", token)
}
