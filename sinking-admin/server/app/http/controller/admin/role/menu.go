package role

import (
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Menu 角色菜单树
func Menu(c *context.Context) {
	data := service.Rbac.GetAllMenuTreeByStatusEnabled()
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看角色可选菜单", "查看角色可选菜单列表")
	c.SuccessWithData("获取数据成功", data)
}
