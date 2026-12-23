package task

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// Create 创建数据
func (r *Repository) Create(data *model.Task) error {
	if data == nil {
		return nil
	}
	return r.Database.Db.Create(data).Error
}

// CreateDefaults 多实例启动时只补齐缺失的内建任务，保留已修改的调度配置。
func (r *Repository) CreateDefaults(list []*model.Task) error {
	return r.Database.Db.Clauses(clause.OnConflict{DoNothing: true}).Create(list).Error
}
