package cluster

import (
	"time"

	"server/app/model"
	"server/app/util/str"

	"gorm.io/gorm"
)

// Create 插入数据
func (r *Repository) Create(data *model.Cluster) error {
	return r.Database.Db.Create(&data).Error
}

// Save 保存数据
func (r *Repository) Save(clusters []*model.Cluster) error {
	return r.Database.Transaction(func(tx *gorm.DB) error {
		now := str.DateTime(time.Now())
		for _, data := range clusters {
			result := tx.Model(&model.Cluster{}).Where("address = ?", data.Address).Updates(map[string]interface{}{
				"status": data.Status, "last_heart": data.LastHeart, "update_time": now,
			})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				if err := tx.Create(data).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
