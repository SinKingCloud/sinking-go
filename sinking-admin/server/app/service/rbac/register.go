package rbac

import (
	"server/app/constant"
	"server/app/model"
	"sort"
	"strings"
)

// RegisterPermissions 异步注册后台权限
func (s *service) RegisterPermissions(routes map[string]string) {
	if len(routes) == 0 {
		return
	}
	go func() {
		if !s.cache.Lock(constant.LockPermissionRegister, constant.LockTimePermissionRegister) {
			return
		}
		defer s.cache.UnLock(constant.LockPermissionRegister)

		// 以权限编码为唯一标识，新增或更新对应的名称和路径。
		codes := make([]string, 0, len(routes))
		permissions := make([]*model.RbacPermission, 0, len(routes))
		paths := make([]string, 0, len(routes)*2)
		for path, name := range routes {
			code := strings.Trim(strings.ReplaceAll(path, "/", ":"), ":")
			codes = append(codes, code)
			paths = append(paths, path)
			permissions = append(permissions, &model.RbacPermission{Name: name, Code: code, Path: path})
		}
		records, err := s.repositoryRbacPermission.SelectByCodes(codes)
		if err != nil {
			return
		}
		for _, record := range records {
			paths = append(paths, record.Path)
		}
		sort.Slice(permissions, func(i, j int) bool {
			return permissions[i].Code < permissions[j].Code
		})
		if err = s.repositoryRbacPermission.Save(permissions); err != nil {
			return
		}
		s.clearCacheWithPermissions(paths)
	}()
}
