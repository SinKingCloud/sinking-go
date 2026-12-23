package message

import (
	"server/app/service"
	"server/app/util/context"
)

// Clear 清空消息
func Clear(c *context.Context) {
	u := c.GetUserInfo()
	if err := service.User.ClearMessages(u.Id); err != nil {
		c.Error(err.Error())
		return
	}
	c.Success("清空消息成功")
}
