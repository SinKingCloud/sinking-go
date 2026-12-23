package admin_role

import "server/app/model"

// CountByRoleIds 根据角色ID集合统计管理员角色关联数量
func (r *Repository) CountByRoleIds(roleIds []int64) (int64, error) {
	if len(roleIds) == 0 {
		return 0, nil
	}
	var total int64
	err := r.Database.Db.
		Model(&model.AdminRole{}).
		Where("role_id IN ?", roleIds).
		Count(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}
