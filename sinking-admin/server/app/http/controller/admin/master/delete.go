package master

import (
	"errors"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Delete 删除用户
func Delete(c *context.Context) {
	var form struct {
		Id int64 `json:"id" default:"" validate:"required,min=1" label:"用户ID"`
	}

	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Id == c.GetUserInfo().Id {
		c.Error("不能删除自身账户")
		return
	}
	err := service.Admin.DeleteUser(form.Id)
	if err != nil {
		c.Error(errors.Join(errors.New("删除数据失败"), err).Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventDelete, "删除管理员", "删除管理员["+strconv.FormatInt(form.Id, 10)+"]")
	c.Success("删除数据成功")
}
