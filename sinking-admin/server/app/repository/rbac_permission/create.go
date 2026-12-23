package rbac_permission

import "server/app/model"

// Create 创建权限
func (r *Repository) Create(data *model.RbacPermission) error {
	return r.Database.Db.Create(data).Error
}
