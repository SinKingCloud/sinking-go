package cluster

import (
	"server/app/service"
	"server/app/util/context"
)

// Register 注册集群
func Register(c *context.Context) {
	var form struct {
		Address string `json:"address" default:"" validate:"required" label:"注册地址"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	service.Cluster.Register(form.Address)
	c.Success("注册成功")
}
