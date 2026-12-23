package rbac

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/role_status"
	"server/app/model"
	repositoryRbacRole "server/app/repository/rbac_role"
	"server/app/util/page"
	"server/app/util/str"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
)

// GetRoleInfoById 获取角色详情
func (s *service) GetRoleInfoById(id int64) (*Role, error) {
	info, err := s.repositoryRbacRole.FindById(id)
	if err != nil {
		return nil, errors.Join(errors.New("查询角色失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("该角色不存在")
	}
	menuIds, err := s.repositoryRbacRoleMenu.SelectMenuIdsByRoleId(info.Id)
	if err != nil {
		return nil, errors.Join(errors.New("查询角色菜单失败"), err)
	}
	return &Role{
		Id:         info.Id,
		Name:       info.Name,
		Status:     info.Status,
		MenuIds:    menuIds,
		CreateTime: info.CreateTime,
		UpdateTime: info.UpdateTime,
	}, nil
}

// CreateRole 创建角色
func (s *service) CreateRole(name string, status int, menuIds []int64) error {
	if _, ok := role_status.Map()[status]; !ok {
		return errors.New("状态数据不合法")
	}
	validMenuIds, err := s.validMenuIds(menuIds)
	if err != nil {
		return errors.Join(errors.New("查询菜单失败"), err)
	}
	now := str.DateTime(time.Now())
	roleData := &model.RbacRole{
		Name:       name,
		Status:     status,
		UpdateTime: now,
		CreateTime: now,
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err := s.repositoryRbacRole.Create(roleData, tx)
		if err != nil {
			return errors.Join(errors.New("创建角色失败"), err)
		}
		if roleData.Id <= 0 {
			return errors.New("创建角色失败")
		}
		if len(validMenuIds) > 0 {
			roleMenus := make([]*model.RbacRoleMenu, 0, len(validMenuIds))
			for _, menuId := range validMenuIds {
				roleMenus = append(roleMenus, &model.RbacRoleMenu{
					RoleId:     roleData.Id,
					MenuId:     menuId,
					UpdateTime: now,
					CreateTime: now,
				})
			}
			err = s.repositoryRbacRoleMenu.Creates(roleMenus, tx)
			if err != nil {
				return errors.Join(errors.New("创建角色菜单关联失败"), err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearCacheWithEnums([]string{"role_names"})
	return nil
}

// DeleteRoleByIds 根据ID集合删除角色
func (s *service) DeleteRoleByIds(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	unlockRoles, err := s.lockRoles(ids)
	if err != nil {
		return err
	}
	defer unlockRoles()
	total, err := s.repositoryAdminRole.CountByRoleIds(ids)
	if err != nil {
		return errors.Join(errors.New("查询角色使用情况失败"), err)
	}
	if total > 0 {
		return errors.New("存在用户正在使用该角色，不允许删除")
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err = s.repositoryRbacRoleMenu.DeleteByRoleIds(ids, tx)
		if err != nil {
			return errors.Join(errors.New("删除角色菜单关联失败"), err)
		}
		err = s.repositoryRbacRole.DeleteByIds(ids, tx)
		if err != nil {
			return errors.Join(errors.New("删除角色数据失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearCacheWithRolePermissions(ids)
	s.clearCacheWithRoleMenus(ids)
	s.clearCacheWithEnums([]string{"role_names"})
	return nil
}

// SelectRole 查询角色数据
func (s *service) SelectRole(where *repositoryRbacRole.SelectRole, queryPage *page.Query) (*page.Result[*model.RbacRole], error) {
	if where != nil && where.Status != nil {
		if _, ok := role_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	return s.repositoryRbacRole.Select(where, queryPage)
}

// UpdateRole 更新角色
func (s *service) UpdateRole(id int64, data *repositoryRbacRole.UpdateRole, menuIds *[]int64) error {
	if id <= 0 || data == nil {
		return errors.New("参数错误")
	}
	if data.Status != nil {
		if _, ok := role_status.Map()[*data.Status]; !ok {
			return errors.New("状态数据不合法")
		}
	}
	unlockRoles, err := s.lockRoles([]int64{id})
	if err != nil {
		return err
	}
	defer unlockRoles()
	info, err := s.repositoryRbacRole.FindById(id)
	if err != nil {
		return errors.Join(errors.New("更新失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("该角色不存在")
	}
	hasUpdateData := false
	nameChanged := false
	if data.Name != nil {
		name := *data.Name
		if name == "" {
			return errors.New("名称不能为空")
		}
		if name == info.Name {
			data.Name = nil
		} else {
			hasUpdateData = true
			nameChanged = true
		}
	}
	if data.Status != nil {
		if *data.Status == info.Status {
			data.Status = nil
		} else {
			hasUpdateData = true
		}
	}
	roleMenusChanged := false
	validMenuIds := make([]int64, 0)
	if menuIds != nil {
		validMenuIds, err = s.validMenuIds(*menuIds)
		if err != nil {
			return errors.Join(errors.New("查询数据失败"), err)
		}
		currentMenuIds, err := s.repositoryRbacRoleMenu.SelectMenuIdsByRoleId(id)
		if err != nil {
			return errors.Join(errors.New("查询角色菜单数据失败"), err)
		}
		currentMenuMap := make(map[int64]struct{}, len(currentMenuIds))
		for _, menuId := range currentMenuIds {
			if menuId <= 0 {
				continue
			}
			currentMenuMap[menuId] = struct{}{}
		}
		roleMenusChanged = len(currentMenuMap) != len(validMenuIds)
		if !roleMenusChanged {
			for _, menuId := range validMenuIds {
				if _, ok := currentMenuMap[menuId]; !ok {
					roleMenusChanged = true
					break
				}
			}
		}
	}
	if !hasUpdateData && !roleMenusChanged {
		return nil
	}
	now := str.DateTime(time.Now())
	err = s.database.Transaction(func(tx *gorm.DB) error {
		if hasUpdateData {
			err = s.repositoryRbacRole.UpdateById(id, data, tx)
			if err != nil {
				return errors.Join(errors.New("更新角色失败"), err)
			}
		}
		if roleMenusChanged {
			err = s.repositoryRbacRoleMenu.DeleteByRoleIds([]int64{id}, tx)
			if err != nil {
				return errors.Join(errors.New("更新角色菜单失败"), err)
			}
			if len(validMenuIds) > 0 {
				roleMenus := make([]*model.RbacRoleMenu, 0, len(validMenuIds))
				for _, menuId := range validMenuIds {
					roleMenus = append(roleMenus, &model.RbacRoleMenu{
						RoleId:     id,
						MenuId:     menuId,
						CreateTime: now,
						UpdateTime: now,
					})
				}
				err = s.repositoryRbacRoleMenu.Creates(roleMenus, tx)
				if err != nil {
					return errors.Join(errors.New("角色菜单失败"), err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if nameChanged {
		s.clearCacheWithEnums([]string{"role_names"})
	}
	if roleMenusChanged || data.Status != nil {
		s.clearCacheWithRoleMenus([]int64{id})
		s.clearCacheWithRolePermissions([]int64{id})
	}
	return nil
}

// GetRoleNameEnum 获取角色名称枚举
func (s *service) GetRoleNameEnum(refresh bool) (map[int64]string, error) {
	cacheKey := constant.CacheNameWithEnum + "role_names"
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var result map[int64]string
			if err := json.Unmarshal([]byte(data), &result); err == nil {
				return result, nil
			}
		}
	}
	maps, err := s.repositoryRbacRole.SelectIdNameMap()
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(maps); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithEnum)
	}
	return maps, nil
}

// validMenuIds 保留存在的菜单编号，按提交顺序去重。
func (s *service) validMenuIds(menuIds []int64) ([]int64, error) {
	ids := make([]int64, 0, len(menuIds))
	seen := make(map[int64]bool, len(menuIds))
	for _, id := range menuIds {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return ids, nil
	}
	menus, err := s.repositoryRbacMenu.SelectByIds(ids)
	if err != nil {
		return nil, err
	}
	clear(seen)
	for _, item := range menus {
		if item != nil {
			seen[item.Id] = true
		}
	}
	result := ids[:0]
	for _, id := range ids {
		if seen[id] {
			result = append(result, id)
		}
	}
	return result, nil
}

// LockRolesForAssignment 锁定新旧角色，确保分配期间角色不会被删除。调用方在事务结束后释放锁。
func (s *service) LockRolesForAssignment(currentRoleIds, roleIds []int64) (func(), error) {
	ids := make([]int64, 0, len(currentRoleIds)+len(roleIds))
	ids = append(ids, currentRoleIds...)
	ids = append(ids, roleIds...)
	unlock, err := s.lockRoles(ids)
	if err != nil {
		return nil, err
	}
	if len(roleIds) == 0 {
		return unlock, nil
	}
	roles, err := s.repositoryRbacRole.SelectByIds(roleIds)
	if err != nil {
		unlock()
		return nil, errors.Join(errors.New("查询角色失败"), err)
	}
	if len(roles) != len(roleIds) {
		unlock()
		return nil, errors.New("存在角色不存在")
	}
	return unlock, nil
}

// lockRoles 对角色ID集合按顺序加锁，避免重叠角色操作并发执行
func (s *service) lockRoles(roleIds []int64) (func(), error) {
	if len(roleIds) == 0 {
		return func() {}, nil
	}
	idMap := make(map[int64]struct{}, len(roleIds))
	ids := make([]int64, 0, len(roleIds))
	for _, roleId := range roleIds {
		if roleId <= 0 {
			continue
		}
		if _, ok := idMap[roleId]; ok {
			continue
		}
		idMap[roleId] = struct{}{}
		ids = append(ids, roleId)
	}
	if len(ids) == 0 {
		return func() {}, nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	releases := make([]func(), 0, len(ids))
	unlockAll := func() {
		for _, release := range releases {
			release()
		}
	}
	for _, id := range ids {
		key := constant.LockRole + strconv.FormatInt(id, 10)
		unlock, ok := s.cache.Lock(key, constant.LockTimeRole)
		if !ok {
			unlockAll()
			return nil, errors.New("系统繁忙,请稍候重试")
		}
		releases = append(releases, unlock)
	}
	return unlockAll, nil
}
