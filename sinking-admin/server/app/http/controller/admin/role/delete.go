package role

import (
	"errors"
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Delete 删除角色
func Delete(c *context.Context) {
	var form struct {
		Ids []int64 `json:"ids" default:"" validate:"required,min=1,max=1000,unique" label:"ID列表"`
	}

	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.Rbac.DeleteRoleByIds(form.Ids)
	if err != nil {
		c.Error(errors.Join(errors.New("删除数据失败"), err).Error())
	} else {
		_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventDelete, "删除角色", "删除角色"+fmt.Sprint(form.Ids))
		c.Success("删除数据成功")
	}
}
