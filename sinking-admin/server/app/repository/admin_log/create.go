package admin_log

import (
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Create 创建管理员操作日志
func (r *Repository) Create(data *model.AdminLog, tx ...*gorm.DB) error {
	if data == nil {
		return nil
	}
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(data).Error
}
