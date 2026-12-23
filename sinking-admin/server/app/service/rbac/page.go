package rbac

import (
	"server/app/constant"
	"server/app/enum/menu_status"
	"server/app/enum/menu_type"
	"server/app/model"
	repositoryRbacMenu "server/app/repository/rbac_menu"
	"server/app/util/page"
)

// GetPageControlsByUserId 根据用户ID获取页面控件
func (s *service) GetPageControlsByUserId(userId int64, code string) []*UserControl {
	var controls []*UserControl
	info, err := s.getMenuByCode(code, false)
	if err != nil || info == nil || info.Id <= 0 {
		return controls
	}
	//拿到页面下的控件数据
	menus, err := s.getMenusByParentId(info.Id, false)
	if err != nil || len(menus) == 0 {
		return controls
	}
	if userId == constant.SuperAdminUserId {
		controls = make([]*UserControl, 0, len(menus))
		for _, item := range menus {
			if item == nil || item.Id <= 0 {
				continue
			}
			controls = append(controls, &UserControl{
				Code: item.Code,
				Name: item.Name,
				Icon: item.Icon,
			})
		}
		return controls
	}
	tempMap := make(map[int64]struct{}, len(menus))
	controlMap := make(map[int64]*model.RbacMenu, len(menus))
	for _, item := range menus {
		tempMap[item.Id] = struct{}{}
		controlMap[item.Id] = item
	}
	//根据用户ID查询用户角色，获取到所有角色ID
	roleIds, err := s.getRoleIdsByUserId(userId, false)
	if err != nil || len(roleIds) == 0 {
		return controls
	}
	//根据角色ID查询到所有菜单ID
	authControlMap := make(map[int64]struct{}, len(menus))
	for _, roleId := range roleIds {
		roleMenuIds, err2 := s.getRoleMenuIdsByRoleId(roleId, false)
		if err2 == nil && roleMenuIds != nil {
			for _, roleMenuId := range roleMenuIds {
				if _, ok := tempMap[roleMenuId]; ok {
					authControlMap[roleMenuId] = struct{}{}
				}
			}
		}
	}
	controls = make([]*UserControl, 0, len(authControlMap))
	for _, item := range menus {
		if _, ok := authControlMap[item.Id]; ok {
			value := controlMap[item.Id]
			if value == nil {
				continue
			}
			controls = append(controls, &UserControl{
				Code: value.Code,
				Name: value.Name,
				Icon: value.Icon,
			})
		}
	}
	return controls
}

// GetUserMenuTree 获取用户菜单
func (s *service) GetUserMenuTree(userId int64) []*UserMenuTree {
	formatMenus := func(list []*MenuTree) []*UserMenuTree {
		if len(list) == 0 {
			return nil
		}
		var format func(list []*MenuTree) []*UserMenuTree
		format = func(list []*MenuTree) []*UserMenuTree {
			if len(list) == 0 {
				return nil
			}
			result := make([]*UserMenuTree, 0, len(list))
			for _, item := range list {
				if item == nil {
					continue
				}
				result = append(result, &UserMenuTree{
					Code:     item.Code,
					Name:     item.Name,
					Type:     item.Type,
					Icon:     item.Icon,
					Sort:     item.Sort,
					Children: format(item.Children),
				})
			}
			return result
		}
		return format(list)
	}
	if userId == constant.SuperAdminUserId {
		menus, err := s.repositoryRbacMenu.SelectWithStatus(menu_status.Enable)
		if err != nil || len(menus) == 0 {
			return nil
		}
		list := make([]*model.RbacMenu, 0, len(menus))
		for _, item := range menus {
			if item == nil || item.Id <= 0 || (item.Type != menu_type.Dir && item.Type != menu_type.Page) {
				continue
			}
			list = append(list, item)
		}
		return formatMenus(s.buildMenuTree(list))
	}
	//根据用户ID查询用户角色，获取到所有角色ID
	roleIds, err := s.getRoleIdsByUserId(userId, false)
	if err != nil || len(roleIds) == 0 {
		return nil
	}
	//根据角色ID查询到所有菜单ID
	var menuIds []int64
	tempMap := make(map[int64]struct{}, 200)
	for _, roleId := range roleIds {
		roleMenuIds, err2 := s.getRoleMenuIdsByRoleId(roleId, false)
		if err2 == nil && roleMenuIds != nil {
			for _, roleMenuId := range roleMenuIds {
				if _, ok := tempMap[roleMenuId]; !ok {
					tempMap[roleMenuId] = struct{}{}
					menuIds = append(menuIds, roleMenuId)
				}
			}
		}
	}
	//去重菜单ID后根据菜单ID查询菜单信息
	menus, err := s.repositoryRbacMenu.SelectByIdsWithStatusAndType(menuIds, menu_status.Enable, []int{menu_type.Dir, menu_type.Page})
	if err != nil || len(menus) == 0 {
		return nil
	}
	//返回菜单树
	tree := s.buildMenuTree(menus)
	return formatMenus(tree)
}

// GetPageControlsByMenuId 获取页面控件
func (s *service) GetPageControlsByMenuId(id int64, where *repositoryRbacMenu.SelectMenu, queryPage *page.Query) (*page.Result[*Control], error) {
	var controls []*Control
	if id <= 0 {
		return page.New(queryPage, 0, controls), nil
	}
	if where == nil {
		where = &repositoryRbacMenu.SelectMenu{}
	}
	where.ParentId = &id
	controlType := int(menu_type.Control)
	where.Type = &controlType
	result, err := s.repositoryRbacMenu.Select(where, queryPage)
	if err != nil {
		return nil, err
	}
	menus := result.List
	n := len(menus)
	permissionCodeMap := make(map[int64][]string, n)
	if n > 0 {
		menuIds := make([]int64, 0, n)
		for _, item := range menus {
			if item == nil || item.Id <= 0 {
				continue
			}
			menuIds = append(menuIds, item.Id)
		}
		menuPermissions, err := s.repositoryRbacMenuPermission.SelectByMenuIds(menuIds)
		if err != nil {
			return nil, err
		}
		tempMap := make(map[int64]map[string]struct{}, n)
		for _, item := range menuPermissions {
			if item == nil || item.MenuId <= 0 || item.PermissionCode == "" {
				continue
			}
			if _, ok := tempMap[item.MenuId]; !ok {
				tempMap[item.MenuId] = make(map[string]struct{}, 5)
			}
			if _, ok := tempMap[item.MenuId][item.PermissionCode]; ok {
				continue
			}
			tempMap[item.MenuId][item.PermissionCode] = struct{}{}
			permissionCodeMap[item.MenuId] = append(permissionCodeMap[item.MenuId], item.PermissionCode)
		}
	}
	controls = make([]*Control, 0, len(result.List))
	for _, item := range result.List {
		if item == nil || item.Id <= 0 {
			controls = append(controls, nil)
			continue
		}
		controls = append(controls, &Control{
			Id:              item.Id,
			Code:            item.Code,
			Name:            item.Name,
			Icon:            item.Icon,
			PermissionCodes: permissionCodeMap[item.Id],
			Status:          item.Status,
			CreateTime:      item.CreateTime,
			UpdateTime:      item.UpdateTime,
		})
	}
	return &page.Result[*Control]{
		Total:            result.Total,
		Page:             result.Page,
		PageSize:         result.PageSize,
		List:             controls,
		HasMore:          result.HasMore,
		NextCursorId:     result.NextCursorId,
		NextCursorLastId: result.NextCursorLastId,
	}, nil
}
