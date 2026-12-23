package admin

import (
	"errors"
	"server/app/model"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// AssignRoleToUser 分配管理员角色
func (s *service) AssignRoleToUser(userId int64, roleIds []int64) error {
	if userId <= 0 {
		return errors.New("用户ID错误")
	}
	unlock, ok := s.lockUser(userId)
	if !ok {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer unlock()

	info, err := s.repositoryAdmin.FindById(userId)
	if err != nil {
		return errors.Join(errors.New("查询用户失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("该用户不存在")
	}
	currentRoleIds, err := s.repositoryAdminRole.SelectRoleIdsByUserId(userId)
	if err != nil {
		return errors.Join(errors.New("查询用户角色失败"), err)
	}
	queryRoleIds := make([]int64, 0, len(roleIds))
	roleIdMap := make(map[int64]struct{}, len(roleIds))
	for _, roleId := range roleIds {
		if roleId <= 0 {
			return errors.New("角色ID错误")
		}
		if _, ok := roleIdMap[roleId]; ok {
			continue
		}
		roleIdMap[roleId] = struct{}{}
		queryRoleIds = append(queryRoleIds, roleId)
	}
	unlockRoles, err := s.rbacService.LockRolesForAssignment(currentRoleIds, queryRoleIds)
	if err != nil {
		return err
	}
	defer unlockRoles()

	// 仓储返回去重后的角色 ID，集合相同时保留原关联记录。
	if len(currentRoleIds) == len(queryRoleIds) {
		same := true
		for _, roleId := range currentRoleIds {
			if _, ok := roleIdMap[roleId]; !ok {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}

	now := str.DateTime(time.Now())
	userRoles := make([]*model.AdminRole, 0, len(queryRoleIds))
	for _, roleId := range queryRoleIds {
		userRoles = append(userRoles, &model.AdminRole{
			UserId:     userId,
			RoleId:     roleId,
			UpdateTime: now,
			CreateTime: now,
		})
	}
	err = s.database.Transaction(func(tx *gorm.DB) error {
		err = s.repositoryAdminRole.DeleteByUserId(userId, tx)
		if err != nil {
			return errors.Join(errors.New("删除用户角色关联失败"), err)
		}
		if len(userRoles) == 0 {
			return nil
		}
		err = s.repositoryAdminRole.Creates(userRoles, tx)
		if err != nil {
			return errors.Join(errors.New("创建用户角色关联失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.rbacService.ClearUserRoleCache(userId)
	return nil
}
