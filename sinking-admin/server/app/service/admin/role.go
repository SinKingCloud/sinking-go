package admin

import (
	"errors"
	"server/app/constant"
	"strconv"
)

// AssignRole 分配用户角色
func (s *service) AssignRole(userId int64, roleIds []int64) error {
	if s.rbacService == nil {
		return errors.New("权限服务未初始化")
	}
	lockKey := constant.LockUserOperate + strconv.FormatInt(userId, 10)
	if !s.cache.Lock(lockKey, constant.LockTimeUserOperate) {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer s.cache.UnLock(lockKey)

	info, err := s.repositoryAdmin.FindById(userId)
	if err != nil {
		return errors.Join(errors.New("查询用户失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("该用户不存在")
	}
	return s.rbacService.AssignRoleToUser(userId, roleIds)
}
