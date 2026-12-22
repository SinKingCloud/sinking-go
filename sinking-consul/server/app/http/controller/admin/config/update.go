package config

import (
	"encoding/json"

	"server/app/enum/log_type"
	"server/app/model"
	"server/app/service"
	"server/app/service/cluster"
	"server/app/util/context"
)

// Update 编辑配置
func Update(c *context.Context) {
	var form struct {
		Keys    []*model.Config `json:"keys" default:"" validate:"required,min=1,max=1000" label:"配置列表"`
		Type    string          `json:"type" default:"" validate:"omitempty" label:"配置类型"`
		Content *string         `json:"content" validate:"omitempty" label:"配置内容"`
		Status  string          `json:"status" default:"" validate:"omitempty,numeric" label:"状态"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	// BindAll 忽略 JSON 类型错误，不能把解析失败的内容当作空串写入。
	if body := c.Body(); body != "" && json.Unmarshal([]byte(body), &form) != nil {
		c.Error("json参数绑定失败")
		return
	}
	data := cluster.ConfigUpdateValidate(form)
	if err := service.Cluster.UpdateConfig(&data); err != nil {
		c.Error(err.Error())
		return
	}
	service.Log.Create(c.GetRequestIp(), log_type.EventUpdate, "修改服务配置", "修改服务配置数据")
	c.Success("修改成功")
}
