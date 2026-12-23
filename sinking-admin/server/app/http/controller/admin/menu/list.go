package menu

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// List 菜单列表
func List(c *context.Context) {
	list := service.Rbac.GetAllMenuTreeByDirAndPage()
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看菜单列表", "查看菜单列表")
	c.SuccessWithData("获取数据成功", list)
}
