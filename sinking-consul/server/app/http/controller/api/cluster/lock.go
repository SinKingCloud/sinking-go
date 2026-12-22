package cluster

import (
	"server/app/service"
	"server/app/util/context"
)

// Lock 分布式锁
func Lock(c *context.Context) {
	var form struct {
		Owner  string `json:"owner" validate:"omitempty,max=100" label:"锁标识"`
		Status int    `json:"status" default:"" validate:"oneof=0 1" label:"锁状态"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Status == 0 {
		err := service.Cluster.SyncDataLock(form.Owner)
		if err != nil {
			c.Error(err.Error())
			return
		}
		c.Success("上锁成功")
	} else {
		err := service.Cluster.SyncDataUnLock(form.Owner)
		if err != nil {
			c.Error(err.Error())
			return
		}
		c.Success("解锁成功")
	}
}
