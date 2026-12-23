package dashboard

import (
	"server/app/service"
	"server/app/util/context"
)

// Service 服务数量
func Service(c *context.Context) {
	data := service.Admin.GetServiceCount()
	c.SuccessWithData("获取数据成功", data)
}
