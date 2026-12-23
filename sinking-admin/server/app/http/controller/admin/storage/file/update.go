package file

import (
	"fmt"
	"server/app/enum/user_log_type"
	repositoryFile "server/app/repository/file"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Update 更新数据
func Update(c *context.Context) {
	var form struct {
		Ids    []int64 `json:"ids" default:"" validate:"required,min=1,max=1000,unique" label:"ID列表"`
		Status string  `json:"status" default:"" validate:"omitempty,numeric" label:"状态"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := &repositoryFile.UpdateFile{}
	if form.Status != "" {
		status, err := strconv.Atoi(form.Status)
		if err != nil {
			c.Error("状态参数错误")
			return
		}
		data.Status = &status
	}
	err := service.Storage.UpdateFiles(form.Ids, data)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, "修改文件状态", fmt.Sprintf("修改文件%v的状态", form.Ids))
	c.Success("更新数据成功")
}
