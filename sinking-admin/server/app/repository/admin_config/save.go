package admin_config

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// Save 批量保存配置，已存在的配置只更新值和更新时间。
func (r *Repository) Save(configs []*model.AdminConfig) error {
	if len(configs) == 0 {
		return nil
	}
	return r.Database.Db.Omit("Id").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "admin_id"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "update_time"}),
	}).CreateInBatches(configs, 1000).Error
}
