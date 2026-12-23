package admin

import (
	"errors"
	"server/app/constant"
	"strconv"

	"gorm.io/gorm"
)

// DeleteUser 删除用户
func (s *service) DeleteUser(id int64) error {
	if id <= 0 {
		return nil
	}
	unlock, ok := s.lockUser(id)
	if !ok {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer unlock()
	uidStr := strconv.FormatInt(id, 10)
	var tokens []string
	err := s.database.Transaction(func(tx *gorm.DB) error {
		err := s.repositoryRbacUserRole.DeleteByUserId(id, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户角色关联失败"), err)
		}
		tokens, err = s.deleteSessionsByUserId(id, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户会话失败"), err)
		}
		err = s.repositoryAdminConfig.DeleteByAdminId(id, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户配置失败"), err)
		}
		err = s.repositoryAdminLog.DeleteByUserId(id, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户操作日志失败"), err)
		}
		err = s.repositoryAdmin.DeleteById(id, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearSessionCache(tokens...)
	s.cache.Delete(
		constant.CacheNameWithAdminUserInfo+uidStr,
		constant.CacheNameWithUserRoles+uidStr,
		constant.CacheNameWithAdminUserVerify+uidStr,
	)
	return nil
}
