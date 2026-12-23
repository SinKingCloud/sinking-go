package rbac

import (
	"server/app/model"
	"sort"
	"strings"
)

// RegisterPermissions 注册后台权限
func (s *service) RegisterPermissions() error {
	routes := map[string]string{
		"/admin/config/ui":              "界面配置",
		"/admin/config/web":             "网站配置",
		"/admin/config/aliyun":          "阿里云配置",
		"/admin/cron/list":              "任务列表",
		"/admin/cron/update":            "更新任务",
		"/admin/cron/delete":            "删除任务",
		"/admin/cron/create":            "创建任务",
		"/admin/cron/info":              "任务详情",
		"/admin/cron/run":               "执行任务",
		"/admin/cron/log":               "任务日志",
		"/admin/storage/channel/list":   "存储列表",
		"/admin/storage/channel/info":   "存储详情",
		"/admin/storage/channel/create": "创建存储",
		"/admin/storage/channel/delete": "删除存储",
		"/admin/storage/channel/update": "更新存储",
		"/admin/storage/file/list":      "文件列表",
		"/admin/storage/file/delete":    "删除文件",
		"/admin/storage/file/update":    "修改文件",
		"/admin/storage/scene/list":     "场景列表",
		"/admin/storage/scene/create":   "创建场景",
		"/admin/storage/scene/delete":   "删除场景",
		"/admin/storage/scene/update":   "更新场景",
		"/admin/master/role":            "分配角色",
		"/admin/master/list":            "管理员列表",
		"/admin/master/create":          "创建管理员",
		"/admin/master/update":          "修改管理员",
		"/admin/master/delete":          "删除管理员",
		"/admin/master/session":         "管理员会话列表",
		"/admin/master/log":             "管理员操作日志",
		"/admin/master/logout":          "注销管理员会话",
		"/admin/menu/list":              "菜单列表",
		"/admin/menu/info":              "菜单或控件详情",
		"/admin/menu/controls":          "查看页面控件列表",
		"/admin/menu/create":            "创建页面或控件",
		"/admin/menu/update":            "修改页面或控件",
		"/admin/menu/delete":            "删除页面或控件",
		"/admin/pay/config":             "支付配置",
		"/admin/pay/balance/info":       "用户余额详情",
		"/admin/pay/balance/operate":    "用户余额操作",
		"/admin/pay/balance/log":        "用户余额明细",
		"/admin/pay/channel/list":       "支付通道列表",
		"/admin/pay/channel/update":     "更新支付通道",
		"/admin/pay/channel/create":     "创建支付通道",
		"/admin/pay/channel/delete":     "删除支付通道",
		"/admin/pay/channel/info":       "支付通道详情",
		"/admin/pay/log/list":           "订单日志列表",
		"/admin/pay/log/info":           "订单日志详情",
		"/admin/pay/order/list":         "系统订单列表",
		"/admin/pay/order/info":         "系统订单详情",
		"/admin/pay/order/deliver":      "系统订单发货",
		"/admin/pay/order/refound":      "系统订单退款",
		"/admin/pay/order/clear":        "系统订单清理",
		"/admin/permission/list":        "权限列表",
		"/admin/permission/create":      "创建权限",
		"/admin/permission/update":      "修改权限",
		"/admin/permission/delete":      "删除权限",
		"/admin/role/list":              "角色列表",
		"/admin/role/info":              "角色详情",
		"/admin/role/menu":              "角色菜单",
		"/admin/role/create":            "创建角色",
		"/admin/role/update":            "修改角色",
		"/admin/role/delete":            "删除角色",
		"/admin/user/list":              "用户列表数据",
		"/admin/user/update":            "修改用户信息",
		"/admin/user/session":           "用户会话列表",
		"/admin/user/logout":            "注销用户会话",
		"/admin/user/certificate":       "用户实名信息",
	}
	codes := make([]string, 0, len(routes))
	permissions := make(map[string]*model.RbacPermission, len(routes))
	for path, name := range routes {
		code := strings.ReplaceAll(strings.Trim(path, "/"), "/", ":")
		codes = append(codes, code)
		permissions[code] = &model.RbacPermission{Name: name, Code: code, Path: path}
	}
	records, err := s.repositoryRbacPermission.SelectByCodes(codes)
	if err != nil {
		return err
	}
	var paths []string
	for _, record := range records {
		permission := permissions[record.Code]
		if permission != nil && permission.Name == record.Name && permission.Path == record.Path {
			delete(permissions, record.Code)
			continue
		}
		paths = append(paths, record.Path)
	}
	if len(permissions) == 0 {
		return nil
	}

	// 多个实例按相同顺序写入，避免交叉等待行锁。
	list := make([]*model.RbacPermission, 0, len(permissions))
	for _, permission := range permissions {
		list = append(list, permission)
		paths = append(paths, permission.Path)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Code < list[j].Code })
	if err := s.repositoryRbacPermission.Save(list); err != nil {
		return err
	}
	s.clearCacheWithPermissions(paths)
	s.clearCacheWithEnums([]string{"permission"})
	return nil
}
