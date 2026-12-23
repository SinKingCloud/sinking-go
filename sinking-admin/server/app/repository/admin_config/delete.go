package admin_config

import (
	"server/app/model"

	"gorm.io/gorm"
)

// DeleteByAdminId 根据管理员ID删除个人配置
func (r *Repository) DeleteByAdminId(adminId int64, tx ...*gorm.DB) error {
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	return db.Where("admin_id = ?", adminId).Delete(&model.AdminConfig{}).Error
}
