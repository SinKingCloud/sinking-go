package rbac

import (
	"encoding/json"
	"errors"
	"fmt"
	"server/app/constant"
	"server/app/enum/menu_status"
	"server/app/enum/menu_type"
	"server/app/model"
	repositoryRbacMenu "server/app/repository/rbac_menu"
	"server/app/util/str"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// GetAllMenuTreeByDirAndPage 获取所有菜单树状数据
func (s *service) GetAllMenuTreeByDirAndPage() []*MenuTree {
	menus, err := s.repositoryRbacMenu.SelectWithType([]int{menu_type.Dir, menu_type.Page})
	if err != nil {
		return nil
	}
	return s.buildMenuTree(menus)
}

// GetAllMenuTreeByStatusEnabled 获取菜单树带控件
func (s *service) GetAllMenuTreeByStatusEnabled() []*MenuTree {
	menus, err := s.repositoryRbacMenu.SelectWithStatus(menu_status.Enable)
	if err != nil {
		return nil
	}
	return s.buildMenuTree(menus)
}

// GetMenuOrControlInfoById 根据ID获取菜单或控件信息
func (s *service) GetMenuOrControlInfoById(id int64) (interface{}, error) {
	info, err := s.repositoryRbacMenu.FindById(id)
	if err != nil {
		return nil, errors.Join(errors.New("查询数据失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("该数据不存在")
	}
	if info.Type != menu_type.Control {
		return &MenuInfo{
			Id:         info.Id,
			Code:       info.Code,
			Name:       info.Name,
			Icon:       info.Icon,
			Type:       info.Type,
			Sort:       info.Sort,
			Status:     info.Status,
			CreateTime: info.CreateTime,
			UpdateTime: info.UpdateTime,
		}, nil
	}
	codes, err := s.repositoryRbacMenuPermission.SelectPermissionCodesByMenuId(info.Id)
	if err != nil {
		return nil, errors.Join(errors.New("查询权限数据失败"), err)
	}
	return &ControlInfo{
		Id:              info.Id,
		Code:            info.Code,
		Name:            info.Name,
		Icon:            info.Icon,
		Type:            info.Type,
		PermissionCodes: codes,
		Status:          info.Status,
		CreateTime:      info.CreateTime,
		UpdateTime:      info.UpdateTime,
	}, nil
}

// DeleteMenuOrControlByIds 根据ID列表删除菜单或控件数据
func (s *service) DeleteMenuOrControlByIds(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if !s.cache.Lock(constant.LockMenuOperate, constant.LockTimeMenuOperate) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(constant.LockMenuOperate)
	menus, err := s.repositoryRbacMenu.SelectAll()
	if err != nil {
		return errors.Join(errors.New("查询菜单数据失败"), err)
	}
	if len(menus) == 0 {
		return nil
	}
	menuMap := make(map[int64]*model.RbacMenu, len(menus))
	childrenMap := make(map[int64][]int64, len(menus))
	for _, item := range menus {
		if item == nil || item.Id <= 0 {
			continue
		}
		menuMap[item.Id] = item
		childrenMap[item.ParentId] = append(childrenMap[item.ParentId], item.Id)
	}
	deleteMap := make(map[int64]*model.RbacMenu, len(ids))
	var loadChildren func(menuId int64)
	loadChildren = func(menuId int64) {
		if _, ok := deleteMap[menuId]; ok {
			return
		}
		info, ok := menuMap[menuId]
		if !ok || info == nil {
			return
		}
		deleteMap[menuId] = info
		for _, childId := range childrenMap[menuId] {
			loadChildren(childId)
		}
	}
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		loadChildren(id)
	}
	if len(deleteMap) == 0 {
		return nil
	}
	deleteIds := make([]int64, 0, len(deleteMap))
	deleteMenus := make([]*model.RbacMenu, 0, len(deleteMap))
	for _, item := range deleteMap {
		if item == nil || item.Id <= 0 {
			continue
		}
		deleteIds = append(deleteIds, item.Id)
		deleteMenus = append(deleteMenus, item)
	}
	if len(deleteIds) == 0 {
		return nil
	}
	roleIds, err := s.repositoryRbacRoleMenu.SelectRoleIdsByMenuIds(deleteIds)
	if err != nil {
		return errors.Join(errors.New("查询角色菜单关联失败"), err)
	}
	unlockRoles, err := s.lockRoles(roleIds)
	if err != nil {
		return err
	}
	defer unlockRoles()
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err = s.repositoryRbacMenuPermission.DeleteByMenuIds(deleteIds, tx)
		if err != nil {
			return errors.Join(errors.New("删除菜单权限关联失败"), err)
		}
		err = s.repositoryRbacRoleMenu.DeleteByMenuIds(deleteIds, tx)
		if err != nil {
			return errors.Join(errors.New("删除角色菜单关联失败"), err)
		}
		err = s.repositoryRbacMenu.DeleteByIds(deleteIds, tx)
		if err != nil {
			return errors.Join(errors.New("删除菜单数据失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearCacheWithRoleMenus(roleIds)
	s.clearCacheWithRolePermissions(roleIds)
	s.clearCacheWithMenus(deleteMenus)
	return nil
}

// CreateMenuOrControl 创建菜单或控件数据
func (s *service) CreateMenuOrControl(parentId int64, code string, name string, icon string, menuType int, sort int, status int, permissionCodes []string) error {
	if parentId <= 0 {
		parentId = 0
	}
	types := menu_type.Map()
	if _, ok := menu_status.Map()[status]; !ok {
		return errors.New("状态数据不合法")
	}
	if _, ok := types[menuType]; !ok {
		return errors.New("类型数据不合法")
	}
	if parentId == 0 && menuType == menu_type.Control {
		return fmt.Errorf("%s类型必须添加在%s类型下", types[menu_type.Control], types[menu_type.Page])
	}
	if (menuType == menu_type.Dir || menuType == menu_type.Page) && len(permissionCodes) > 0 {
		return fmt.Errorf("%s类型不能绑定权限", types[menu_type.Dir])
	}
	if !s.cache.Lock(constant.LockMenuOperate, constant.LockTimeMenuOperate) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(constant.LockMenuOperate)
	info, err := s.repositoryRbacMenu.FindByCode(code)
	if err != nil {
		return errors.Join(errors.New("查询信息失败"), err)
	}
	if info != nil && info.Id > 0 {
		return errors.New("该数据标识已被占用")
	}
	if parentId > 0 {
		info, err = s.repositoryRbacMenu.FindById(parentId)
		if err != nil {
			return errors.Join(errors.New("查询父级信息失败"), err)
		}
		if info == nil || info.Id <= 0 {
			return errors.New("该父级数据不存在")
		}
		if menuType == menu_type.Control && info.Type != menu_type.Page {
			return fmt.Errorf("%s类型必须添加在%s类型下", types[menu_type.Control], types[menu_type.Page])
		}
		if (menuType == menu_type.Page || menuType == menu_type.Dir) && info.Type != menu_type.Dir {
			return fmt.Errorf("%s或%s类型必须添加在%s类型下", types[menu_type.Dir], types[menu_type.Page], types[menu_type.Dir])
		}
	}
	now := str.DateTime(time.Now())
	menuData := &model.RbacMenu{
		ParentId:   parentId,
		Code:       code,
		Name:       name,
		Type:       menuType,
		Icon:       icon,
		Sort:       sort,
		Status:     status,
		CreateTime: now,
		UpdateTime: now,
	}
	permissionCodeMap := make(map[string]struct{}, len(permissionCodes))
	permissionList := make([]*model.RbacMenuPermission, 0, len(permissionCodes))
	for _, permissionCode := range permissionCodes {
		if permissionCode == "" {
			continue
		}
		if _, ok := permissionCodeMap[permissionCode]; ok {
			continue
		}
		permissionCodeMap[permissionCode] = struct{}{}
		permissionList = append(permissionList, &model.RbacMenuPermission{
			PermissionCode: permissionCode,
			CreateTime:     now,
		})
	}
	if len(permissionList) > 0 {
		codes := make([]string, 0, len(permissionList))
		for _, item := range permissionList {
			if item == nil || item.PermissionCode == "" {
				continue
			}
			codes = append(codes, item.PermissionCode)
		}
		permissions, err := s.repositoryRbacPermission.SelectByCodes(codes)
		if err != nil {
			return errors.Join(errors.New("查询权限标识集合失败"), err)
		}
		permissionMap := make(map[string]struct{}, len(permissions))
		for _, item := range permissions {
			if item == nil || item.Code == "" {
				continue
			}
			permissionMap[item.Code] = struct{}{}
		}
		validPermissionList := make([]*model.RbacMenuPermission, 0, len(permissionList))
		for _, item := range permissionList {
			if item == nil || item.PermissionCode == "" {
				continue
			}
			if _, ok := permissionMap[item.PermissionCode]; !ok {
				continue
			}
			validPermissionList = append(validPermissionList, item)
		}
		permissionList = validPermissionList
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err = s.repositoryRbacMenu.Create(menuData, tx)
		if err != nil {
			return err
		}
		if menuData.Id <= 0 || len(permissionList) == 0 {
			return nil
		}
		for _, item := range permissionList {
			if item == nil {
				continue
			}
			item.MenuId = menuData.Id
		}
		return s.repositoryRbacMenuPermission.Creates(permissionList, tx)
	})
	if err != nil {
		return errors.Join(errors.New("创建失败"), err)
	}
	s.clearCacheWithMenus([]*model.RbacMenu{menuData})
	return nil
}

// UpdateMenuOrControl 更新菜单或控件数据
func (s *service) UpdateMenuOrControl(id int64, data *repositoryRbacMenu.UpdateMenu, permissionCodes *[]string) error {
	if id <= 0 || data == nil {
		return errors.New("参数错误")
	}
	if data.ParentId != nil {
		if !s.cache.Lock(constant.LockMenuOperate, constant.LockTimeMenuOperate) {
			return errors.New("系统繁忙,请稍候重试")
		}
		defer s.cache.UnLock(constant.LockMenuOperate)
	}
	if data.Status != nil {
		if _, ok := menu_status.Map()[*data.Status]; !ok {
			return errors.New("状态数据不合法")
		}
	}
	info, err := s.repositoryRbacMenu.FindById(id)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("该数据不存在")
	}
	types := menu_type.Map()
	hasUpdateData := false
	newParentId := int64(-1)
	if data.ParentId != nil {
		parentId := *data.ParentId
		if parentId <= 0 {
			parentId = 0
		}
		if parentId == info.Id {
			return errors.New("父级不能是自己")
		}
		if parentId > 0 {
			parentInfo, err := s.repositoryRbacMenu.FindById(parentId)
			if err != nil {
				return errors.Join(errors.New("查询父级数据失败"), err)
			}
			if parentInfo == nil || parentInfo.Id <= 0 {
				return errors.New("该父级数据不存在")
			}
			if info.Type == menu_type.Control && parentInfo.Type != menu_type.Page {
				return fmt.Errorf("%s类型必须添加在%s类型下", types[menu_type.Control], types[menu_type.Page])
			}
			if (info.Type == menu_type.Page || info.Type == menu_type.Dir) && parentInfo.Type != menu_type.Dir {
				return fmt.Errorf("%s或%s类型必须添加在%s类型下", types[menu_type.Dir], types[menu_type.Page], types[menu_type.Dir])
			}
			menus, err := s.repositoryRbacMenu.SelectAll()
			if err != nil {
				return errors.Join(errors.New("查询数据失败"), err)
			}
			childrenMap := make(map[int64][]int64, len(menus))
			for _, item := range menus {
				if item == nil || item.Id <= 0 {
					continue
				}
				childrenMap[item.ParentId] = append(childrenMap[item.ParentId], item.Id)
			}
			targetMap := make(map[int64]struct{}, len(menus))
			var loadChildren func(menuId int64)
			loadChildren = func(menuId int64) {
				if _, ok := targetMap[menuId]; ok {
					return
				}
				targetMap[menuId] = struct{}{}
				for _, childId := range childrenMap[menuId] {
					loadChildren(childId)
				}
			}
			loadChildren(info.Id)
			if _, ok := targetMap[parentId]; ok {
				return errors.New("父级不能是自己的子级")
			}
		} else if info.Type == menu_type.Control {
			return fmt.Errorf("%s类型必须添加在%s类型下", types[menu_type.Control], types[menu_type.Page])
		}
		hasUpdateData = true
		newParentId = parentId
	}
	if data.Name != nil || data.Icon != nil || data.Sort != nil || data.Status != nil {
		hasUpdateData = true
	}
	permissionCodesChanged := false
	permissionList := make([]*model.RbacMenuPermission, 0)
	newPermissionCodeMap := make(map[string]struct{})
	if permissionCodes != nil {
		if info.Type == menu_type.Dir || info.Type == menu_type.Page {
			return fmt.Errorf("%s类型不能绑定权限", types[menu_type.Dir])
		}
		permissionCodesChanged = true
		now := str.DateTime(time.Now())
		codes := *permissionCodes
		permissionCodeMap := make(map[string]struct{}, len(codes))
		for _, permissionCode := range codes {
			if permissionCode == "" {
				continue
			}
			if _, ok := permissionCodeMap[permissionCode]; ok {
				continue
			}
			permissionCodeMap[permissionCode] = struct{}{}
			permissionList = append(permissionList, &model.RbacMenuPermission{
				PermissionCode: permissionCode,
				CreateTime:     now,
			})
		}
		if len(permissionList) > 0 {
			codes = make([]string, 0, len(permissionList))
			for _, item := range permissionList {
				if item == nil || item.PermissionCode == "" {
					continue
				}
				codes = append(codes, item.PermissionCode)
			}
			permissions, err := s.repositoryRbacPermission.SelectByCodes(codes)
			if err != nil {
				return errors.Join(errors.New("查询权限集合失败"), err)
			}
			permissionMap := make(map[string]struct{}, len(permissions))
			for _, item := range permissions {
				if item == nil || item.Code == "" {
					continue
				}
				permissionMap[item.Code] = struct{}{}
			}
			validPermissionList := make([]*model.RbacMenuPermission, 0, len(permissionList))
			for _, item := range permissionList {
				if item == nil || item.PermissionCode == "" {
					continue
				}
				if _, ok := permissionMap[item.PermissionCode]; !ok {
					continue
				}
				validPermissionList = append(validPermissionList, item)
			}
			permissionList = validPermissionList
		}
		for _, item := range permissionList {
			if item == nil || item.PermissionCode == "" {
				continue
			}
			newPermissionCodeMap[item.PermissionCode] = struct{}{}
		}
		oldPermissionCodes, err := s.repositoryRbacMenuPermission.SelectPermissionCodesByMenuId(info.Id)
		if err != nil {
			return errors.Join(errors.New("查询菜单权限集合失败"), err)
		}
		oldPermissionCodeMap := make(map[string]struct{}, len(oldPermissionCodes))
		for _, permissionCode := range oldPermissionCodes {
			if permissionCode == "" {
				continue
			}
			oldPermissionCodeMap[permissionCode] = struct{}{}
		}
		if len(oldPermissionCodeMap) == len(newPermissionCodeMap) {
			same := true
			for permissionCode := range newPermissionCodeMap {
				if _, ok := oldPermissionCodeMap[permissionCode]; !ok {
					same = false
					break
				}
			}
			if same {
				permissionCodesChanged = false
			}
		}
	}
	if !hasUpdateData && !permissionCodesChanged {
		return nil
	}
	roleIds := make([]int64, 0)
	if permissionCodesChanged {
		roleIds, err = s.repositoryRbacRoleMenu.SelectRoleIdsByMenuIds([]int64{info.Id})
		if err != nil {
			return errors.Join(errors.New("查询角色菜单失败"), err)
		}
		unlockRoles, err := s.lockRoles(roleIds)
		if err != nil {
			return err
		}
		defer unlockRoles()
	}
	//更新数据 并重构权限
	err = s.database.Transaction(func(tx *gorm.DB) error {
		if hasUpdateData {
			err = s.repositoryRbacMenu.UpdateById(info.Id, data, tx)
			if err != nil {
				return err
			}
		}
		if permissionCodesChanged {
			err = s.repositoryRbacMenuPermission.DeleteByMenuIds([]int64{info.Id}, tx)
			if err != nil {
				return errors.Join(errors.New("清理旧权限失败"), err)
			}
			if len(permissionList) > 0 {
				for _, item := range permissionList {
					if item == nil {
						continue
					}
					item.MenuId = info.Id
				}
				err = s.repositoryRbacMenuPermission.Creates(permissionList, tx)
				if err != nil {
					return errors.Join(errors.New("保存权限集合失败"), err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	//清理缓存
	clearMenus := []*model.RbacMenu{info}
	if newParentId >= 0 && newParentId != info.ParentId {
		clearMenus = append(clearMenus, &model.RbacMenu{ParentId: newParentId})
	}
	s.clearCacheWithMenus(clearMenus)
	if permissionCodesChanged {
		s.clearCacheWithRolePermissions(roleIds)
	}
	return nil
}

// buildMenuTree 构建菜单树
func (s *service) buildMenuTree(menus []*model.RbacMenu) []*MenuTree {
	menuMap := make(map[int64]*MenuTree, len(menus))
	var rootMenus []*MenuTree
	for _, item := range menus {
		menuMap[item.Id] = &MenuTree{
			Id:   item.Id,
			Code: item.Code,
			Name: item.Name,
			Type: item.Type,
			Icon: item.Icon,
			Sort: item.Sort,
		}
	}
	for _, item := range menus {
		current := menuMap[item.Id]
		if current == nil {
			continue
		}
		if item.ParentId == 0 {
			rootMenus = append(rootMenus, current)
			continue
		}
		if parentMenu, ok := menuMap[item.ParentId]; ok && parentMenu != nil {
			parentMenu.Children = append(parentMenu.Children, current)
			continue
		}
		rootMenus = append(rootMenus, current)
	}
	//菜单排序
	var sortMenus func(list []*MenuTree)
	sortMenus = func(list []*MenuTree) {
		if len(list) == 0 {
			return
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].Sort == list[j].Sort {
				return list[i].Id < list[j].Id
			}
			return list[i].Sort > list[j].Sort
		})
		for _, item := range list {
			if len(item.Children) > 0 {
				sortMenus(item.Children)
			}
		}
	}
	sortMenus(rootMenus)
	return rootMenus
}

// getMenuByCode 根据code查询菜单
func (s *service) getMenuByCode(code string, refresh bool) (menu *model.RbacMenu, err error) {
	cacheKey := constant.CacheNameWithMenus + code
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &menu); err == nil {
				return menu, nil
			}
		}
	}
	menu, err = s.repositoryRbacMenu.FindByCode(code)
	if err != nil {
		return nil, err
	}
	if menu == nil || menu.Id <= 0 {
		return nil, errors.New("菜单不存在")
	}
	if data, err2 := json.Marshal(menu); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithMenus)
	}
	return menu, nil
}

// getMenuByCode 根据code查询菜单
func (s *service) getMenusByParentId(parentId int64, refresh bool) (menus []*model.RbacMenu, err error) {
	cacheKey := constant.CacheNameWithMenuList + strconv.FormatInt(parentId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &menus); err == nil {
				return menus, nil
			}
		}
	}
	menus, err = s.repositoryRbacMenu.SelectByParentIdWithStatusAndType(parentId, menu_status.Enable, int(menu_type.Control))
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(menus); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithMenus)
	}
	return menus, nil
}
