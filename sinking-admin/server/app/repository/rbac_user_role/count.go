package rbac_user_role

import (
	"server/app/model"

	"gorm.io/plugin/dbresolver"
)

// CountByRoleIds 根据角色ID集合统计管理员角色关联数量
func (r *Repository) CountByRoleIds(roleIds []int64) (int64, error) {
	if len(roleIds) == 0 {
		return 0, nil
	}
	var total int64
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacUserRole{}).
		Where("role_id IN ?", roleIds).
		Count(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}
