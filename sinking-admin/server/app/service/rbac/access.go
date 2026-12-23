package rbac

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/role_status"
	"strconv"
)

// CheckUserHasPermission 判断用户是否含有权限
func (s *service) CheckUserHasPermission(userId int64, path string) error {
	if userId == constant.SuperAdminUserId {
		return nil
	}
	//根据path查询数据库，获取path对应的权限code
	perm, err := s.getPermissionByPath(path, false)
	if err != nil {
		return err
	}
	if perm == nil || perm.Id <= 0 {
		return nil
	}
	//存在则根据用户ID查询用户角色，获取到所有角色ID
	roleIds, err := s.getRoleIdsByUserId(userId, false)
	if err != nil {
		return err
	}
	if len(roleIds) <= 0 {
		return errors.New("该账号还未分配权限")
	}
	//根据角色ID查询到所有权限code并是否含有path对应的code
	for _, roleId := range roleIds {
		permissionCodes, err2 := s.getPermissionCodesByRoleId(roleId, false)
		if err2 == nil && permissionCodes != nil {
			for _, permissionCode := range permissionCodes {
				if permissionCode == perm.Code {
					return nil
				}
			}
		}
	}
	return errors.New("无访问权限")
}

// getRoleMenuIdsByRoleId 根据角色ID查询所有菜单ID
func (s *service) getRoleMenuIdsByRoleId(roleId int64, refresh bool) (menuIds []int64, err error) {
	cacheKey := constant.CacheNameWithRoleMenus + strconv.FormatInt(roleId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &menuIds); err == nil {
				return menuIds, nil
			}
		}
	}
	r, err := s.repositoryRbacRole.FindById(roleId)
	if err != nil {
		return nil, err
	}
	if r != nil && r.Id > 0 && r.Status == role_status.Enable {
		menuIds, err = s.repositoryRbacRoleMenu.SelectMenuIdsByRoleId(r.Id)
		if err != nil {
			return nil, err
		}
	}
	if data, err2 := json.Marshal(menuIds); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithRoleMenus)
	}
	return menuIds, nil
}

// getPermissionCodesByRoleId 根据roleId查询角色权限列表
func (s *service) getPermissionCodesByRoleId(roleId int64, refresh bool) (permissionCodes []string, err error) {
	cacheKey := constant.CacheNameWithRolePermissions + strconv.FormatInt(roleId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &permissionCodes); err == nil {
				return permissionCodes, nil
			}
		}
	}
	menuIds, err := s.getRoleMenuIdsByRoleId(roleId, false)
	if err != nil {
		return nil, err
	}
	if len(menuIds) > 0 {
		permissionCodes, err = s.repositoryRbacMenuPermission.SelectPermissionCodesByMenuIds(menuIds)
		if err != nil {
			return nil, err
		}
	}
	if data, err2 := json.Marshal(permissionCodes); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithRolePermissions)
	}
	return permissionCodes, nil
}

// getRoleIdsByUserId 根据userId查询用户角色列表
func (s *service) getRoleIdsByUserId(userId int64, refresh bool) (ids []int64, err error) {
	cacheKey := constant.CacheNameWithUserRoles + strconv.FormatInt(userId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &ids); err == nil {
				return ids, nil
			}
		}
	}
	ids, err = s.repositoryRbacUserRole.SelectRoleIdsByUserId(userId)
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(ids); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithUserRoles)
	}
	return ids, nil
}
