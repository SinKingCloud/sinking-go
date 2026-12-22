package log

import (
	"server/app/model"
)

// Create 插入数据
func (r *Repository) Create(data *model.Log) error {
	return r.Database.Db.Create(&data).Error
}

// CreateBatch 批量插入数据
func (r *Repository) CreateBatch(data []*model.Log) error {
	if len(data) == 0 {
		return nil
	}
	return r.Database.Db.Create(data).Error
}
