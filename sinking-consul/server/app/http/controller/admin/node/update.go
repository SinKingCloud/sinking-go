package node

import (
	"server/app/enum/log_type"
	"server/app/service"
	"server/app/service/cluster"
	"server/app/util/context"
)

// Update 编辑节点
func Update(c *context.Context) {
	var form struct {
		Addresses []string `json:"addresses" default:"" validate:"required,min=1,max=1000,unique" label:"节点列表"`
		Status    string   `json:"status" default:"" validate:"omitempty,numeric" label:"状态"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := cluster.NodeUpdateValidate(form)
	if err := service.Cluster.UpdateNode(&data); err != nil {
		c.Error(err.Error())
		return
	}
	service.Log.Create(c.GetRequestIp(), log_type.EventUpdate, "修改服务节点", "修改服务节点数据")
	c.Success("修改成功")
}
