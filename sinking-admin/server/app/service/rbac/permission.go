package rbac

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/model"
	repositoryRbacPermission "server/app/repository/rbac_permission"
	"server/app/util/page"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// SelectPermission 查询权限数据
func (s *service) SelectPermission(where *repositoryRbacPermission.SelectPermission, queryPage *page.Query) (*page.Result[*model.RbacPermission], error) {
	return s.repositoryRbacPermission.Select(where, queryPage)
}

// UpdatePermissionByIds 批量更新权限数据
func (s *service) UpdatePermissionByIds(ids []int64, data *repositoryRbacPermission.UpdatePermission) error {
	if len(ids) == 0 || data == nil {
		return nil
	}
	perms, err := s.repositoryRbacPermission.SelectByIds(ids)
	if err != nil {
		return err
	}
	err = s.repositoryRbacPermission.UpdateByIds(ids, data)
	if err != nil {
		return errors.Join(errors.New("更新权限数据失败"), err)
	}
	paths := make([]string, 0, len(perms)+1)
	for _, item := range perms {
		if item == nil || item.Path == "" {
			continue
		}
		paths = append(paths, item.Path)
	}
	if data.Path != nil && *data.Path != "" {
		paths = append(paths, *data.Path)
	}
	s.clearCacheWithPermissions(paths)
	s.clearCacheWithEnums([]string{"permission"})
	return nil
}

// DeletePermissionByIds 批量删除权限数据
func (s *service) DeletePermissionByIds(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	perms, err := s.repositoryRbacPermission.SelectByIds(ids)
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(perms))
	codes := make([]string, 0, len(perms))
	for _, item := range perms {
		if item == nil {
			continue
		}
		if item.Path != "" {
			paths = append(paths, item.Path)
		}
		if item.Code != "" {
			codes = append(codes, item.Code)
		}
	}
	menuIds, err := s.repositoryRbacMenuPermission.SelectMenuIdsByPermissionCodes(codes)
	if err != nil {
		return err
	}
	roleIds, err := s.repositoryRbacRoleMenu.SelectRoleIdsByMenuIds(menuIds)
	if err != nil {
		return err
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err = s.repositoryRbacMenuPermission.DeleteByPermissionCodes(codes, tx)
		if err != nil {
			return errors.Join(errors.New("清理菜单权限数据失败"), err)
		}
		err = s.repositoryRbacPermission.DeleteByIds(ids, tx)
		if err != nil {
			return errors.Join(errors.New("清理权限数据失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearCacheWithPermissions(paths)
	s.clearCacheWithRolePermissions(roleIds)
	s.clearCacheWithEnums([]string{"permission"})
	return nil
}

// CreatePermission 创建权限
func (s *service) CreatePermission(data *model.RbacPermission) error {
	if data.Code == "" {
		return errors.New("标识不能为空")
	}
	info, err := s.repositoryRbacPermission.FindByCode(data.Code)
	if err != nil {
		return err
	}
	if info != nil && info.Id > 0 {
		return errors.New("该标识已被使用")
	}
	if data.Path == "" {
		return errors.New("路径不能为空")
	}
	info, err = s.getPermissionByPath(data.Path, false)
	if err != nil {
		return err
	}
	if info != nil && info.Id > 0 {
		return errors.New("该路径已被使用")
	}
	data.UpdateTime = str.DateTime(time.Now())
	data.CreateTime = str.DateTime(time.Now())
	err = s.repositoryRbacPermission.Create(data)
	if err == nil {
		s.clearCacheWithPermissions([]string{data.Path})
		s.clearCacheWithEnums([]string{"permission"})
	}
	return err
}

// GetPermissionEnum 获取权限枚举
func (s *service) GetPermissionEnum(refresh bool) (map[string]string, error) {
	cacheKey := constant.CacheNameWithEnum + "permission"
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			var result map[string]string
			if err := json.Unmarshal([]byte(data), &result); err == nil {
				return result, nil
			}
		}
	}
	permissions, err := s.repositoryRbacPermission.SelectCodeNameMap()
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(permissions); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithEnum)
	}
	return permissions, nil
}

// getPermissionByPath 根据path查询权限
func (s *service) getPermissionByPath(path string, refresh bool) (perm *model.RbacPermission, err error) {
	cacheKey := constant.CacheNameWithPermission + path
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &perm); err == nil {
				return perm, nil
			}
		}
	}
	perm, err = s.repositoryRbacPermission.FindByPath(path)
	if err != nil {
		return nil, err
	}
	if data, err2 := json.Marshal(perm); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithPermission)
	}
	return perm, nil
}
