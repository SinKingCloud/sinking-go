package node

import (
	"server/app/model"
	"server/app/service"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Sync 同步服务
func Sync(c *context.Context) {
	var form struct {
		Group        string `json:"group" default:"" validate:"required" label:"服务组"`
		LastSyncTime int64  `json:"last_sync_time" default:"" validate:"" label:"上次同步时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	var list []*model.Node
	lastOperateTime := service.Node.GetOperateTime(form.Group)
	if form.LastSyncTime <= 0 || form.LastSyncTime != lastOperateTime {
		list = service.Node.GetAllOnlineNodes(form.Group)
	}
	c.SuccessWithData("获取成功", sinking_web.H{
		"last_operate_time": lastOperateTime,
		"list":              list,
	})
}
