package cluster

import (
	"server/app/enum/config_status"
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Delete 删除数据
func Delete(c *context.Context) {
	var form struct {
		NodeVersion int64           `json:"node_version" validate:"omitempty,gt=0" label:"节点版本"`
		Configs     []*model.Config `json:"configs" default:"" validate:"omitempty" label:"配置列表"`
		Nodes       []*model.Node   `json:"nodes" default:"" validate:"omitempty" label:"节点列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if len(form.Configs) > 0 {
		// 旧节点按键删除，新节点只同步删除标记，同一批次不能混用。
		var versioned bool
		for i, item := range form.Configs {
			if item == nil || item.Version < 0 {
				c.Error("配置删除参数错误")
				return
			}
			if i == 0 {
				versioned = item.Version > 0
			}
			if versioned != (item.Version > 0) || (versioned && item.Status != config_status.Deleted) {
				c.Error("配置删除版本或状态错误")
				return
			}
		}
		var err error
		if versioned {
			err = service.Config.Sets(form.Configs)
		} else {
			err = service.Config.DeleteByGroupAndName(form.Configs)
		}
		if err != nil {
			c.Error(err.Error())
			return
		}
	}
	if len(form.Nodes) > 0 {
		addresses := make([]string, 0, len(form.Nodes))
		for _, node := range form.Nodes {
			if node != nil && node.Address != "" {
				addresses = append(addresses, node.Address)
			}
		}
		if len(addresses) > 0 {
			if err := service.Node.DeleteByAddress(addresses, form.NodeVersion); err != nil {
				c.Error(err.Error())
				return
			}
		}
	}
	c.Success("执行成功")
}
