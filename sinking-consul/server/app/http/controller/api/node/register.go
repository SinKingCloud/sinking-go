package node

import (
	"server/app/service"
	"server/app/util/context"
)

// Register 注册服务
func Register(c *context.Context) {
	var form struct {
		Group   string `json:"group" default:"" validate:"required" label:"服务组"`
		Name    string `json:"name" default:"" validate:"required" label:"服务名"`
		Address string `json:"address" default:"" validate:"required" label:"注册地址"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	service.Node.Register(form.Group, form.Name, form.Address)
	c.Success("注册成功")
}
