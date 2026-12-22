package config

import (
	"server/app/model"

	"gorm.io/gorm"
)

// Save 保存有变更的配置，保留源节点的更新时间和创建时间。
func (r *Repository) Save(configs []*model.Config) error {
	return r.Database.Transaction(func(tx *gorm.DB) error {
		for _, data := range configs {
			values := map[string]interface{}{
				"type":        data.Type,
				"hash":        data.Hash,
				"content":     data.Content,
				"status":      data.Status,
				"create_time": data.CreateTime,
				"update_time": updateTime{data.UpdateTime},
			}
			result := tx.Model(&model.Config{}).
				Where("`group` = ? AND name = ?", data.Group, data.Name).
				Updates(values)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				values["group"] = data.Group
				values["name"] = data.Name
				if err := tx.Model(&model.Config{}).Create(values).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
