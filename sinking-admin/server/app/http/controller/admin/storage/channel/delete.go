package channel

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Delete 删除数据
func Delete(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"numeric,min=1" label:"记录ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.Storage.DeleteChannel(form.Id)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventDelete, "删除存储通道", fmt.Sprintf("删除存储通道[%d]", form.Id))
	c.Success("删除数据成功")
}
