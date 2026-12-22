package cluster

import (
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Create 创建数据
func Create(c *context.Context) {
	var form struct {
		Config *model.Config `json:"config" default:"" validate:"omitempty" label:"配置信息"`
		Node   *model.Node   `json:"node" default:"" validate:"omitempty" label:"节点信息"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Config != nil {
		var err error
		if form.Config.Version > 0 {
			err = service.Config.Sets([]*model.Config{form.Config})
		} else {
			err = service.Config.Create(form.Config)
		}
		if err != nil {
			c.Error(err.Error())
			return
		}
	}
	if form.Node != nil {
		if err := service.Node.Create(form.Node); err != nil {
			c.Error(err.Error())
			return
		}
	}
	c.Success("执行成功")
}
