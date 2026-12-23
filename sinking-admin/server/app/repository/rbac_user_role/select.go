package rbac_user_role

import (
	"server/app/model"

	"gorm.io/plugin/dbresolver"
)

// SelectRoleIdsByUserId 根据管理员ID查询角色ID列表
func (r *Repository) SelectRoleIdsByUserId(userId int64) ([]int64, error) {
	var roleIds []int64
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacUserRole{}).
		Distinct("role_id").
		Where("user_id = ?", userId).
		Pluck("role_id", &roleIds).Error
	if err != nil {
		return nil, err
	}
	return roleIds, nil
}

// SelectByUserIds 根据管理员ID集合查询管理员角色关联
func (r *Repository) SelectByUserIds(userIds []int64) ([]*model.RbacUserRole, error) {
	if len(userIds) == 0 {
		return nil, nil
	}
	list := make([]*model.RbacUserRole, 0)
	err := r.Database.BatchExecute(userIds, 1000, func(batch interface{}) error {
		var items []*model.RbacUserRole
		err := r.Database.Db.Clauses(dbresolver.Write).
			Model(&model.RbacUserRole{}).
			Where("user_id IN ?", batch.([]int64)).
			Order("user_id ASC, role_id ASC").
			Find(&items).Error
		if err != nil {
			return err
		}
		list = append(list, items...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}
