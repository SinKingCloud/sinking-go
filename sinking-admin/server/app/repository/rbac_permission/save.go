package rbac_permission

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// Save 按权限编码批量保存，已存在的权限保留原 ID 和创建时间。
func (r *Repository) Save(permissions []*model.RbacPermission) error {
	if len(permissions) == 0 {
		return nil
	}
	return r.Database.Db.Omit("Id").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "path", "update_time"}),
	}).CreateInBatches(permissions, 1000).Error
}
