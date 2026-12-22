package cluster

import (
	"encoding/json"

	"server/app/model"
	"server/app/service"
	"server/app/service/cluster"
	"server/app/util/context"
)

// Update 更新数据
func Update(c *context.Context) {
	var form struct {
		NodeVersion *int64                        `json:"node_version" validate:"omitempty,gt=0" label:"节点版本"`
		Changes     []*model.Config               `json:"changes" label:"配置变更"`
		Configs     *cluster.ConfigUpdateValidate `json:"configs" default:"" validate:"omitempty" label:"配置列表"`
		Nodes       *cluster.NodeUpdateValidate   `json:"nodes" default:"" validate:"omitempty" label:"节点列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if body := c.Body(); body != "" && json.Unmarshal([]byte(body), &form) != nil {
		c.Error("json参数绑定失败")
		return
	}
	if len(form.Changes) > 0 {
		if err := service.Config.Sets(form.Changes); err != nil {
			c.Error(err.Error())
			return
		}
	} else if form.Configs != nil {
		// 旧版只修改状态时也会发送空串；新版显式清空由 changes 同步。
		if form.Configs.Content != nil && *form.Configs.Content == "" {
			form.Configs.Content = nil
		}
		data, err := form.Configs.Updates()
		if err != nil {
			c.Error(err.Error())
			return
		}
		if err := service.Config.UpdateByGroupAndName(form.Configs.Keys, data); err != nil {
			c.Error(err.Error())
			return
		}
	}
	if form.Nodes != nil {
		data, err := form.Nodes.Updates()
		if err != nil {
			c.Error(err.Error())
			return
		}
		data.Version = form.NodeVersion
		if err := service.Node.UpdateByAddresses(form.Nodes.Addresses, data); err != nil {
			c.Error(err.Error())
			return
		}
	}
	c.Success("执行成功")
}
