package file

import (
	"server/app/model"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UpdateByIds 根据 ids 更新数据
func (r *Repository) UpdateByIds(ids []int64, data *UpdateFile) error {
	if data == nil {
		return nil
	}
	updates := make(map[string]interface{})
	if data.Status != nil {
		updates["status"] = *data.Status
	}
	if len(updates) == 0 {
		return nil
	}
	updates["update_time"] = str.DateTime(time.Now())
	return r.Database.Transaction(func(tx *gorm.DB) error {
		return r.Database.BatchExecute(ids, 1000, func(batch interface{}) error {
			return tx.Model(&model.File{}).
				Where("id IN ?", batch.([]int64)).
				Updates(updates).Error
		})
	})
}
