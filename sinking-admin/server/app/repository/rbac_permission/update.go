package rbac_permission

import (
	"server/app/model"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UpdateByIds 根据 ids 更新权限
func (r *Repository) UpdateByIds(ids []int64, data *UpdatePermission) error {
	if len(ids) == 0 || data == nil {
		return nil
	}
	updates := make(map[string]interface{})
	if data.Name != nil {
		updates["name"] = *data.Name
	}
	if data.Path != nil {
		updates["path"] = *data.Path
	}
	if len(updates) == 0 {
		return nil
	}
	updates["update_time"] = str.DateTime(time.Now())
	return r.Database.Transaction(func(tx *gorm.DB) error {
		return r.Database.BatchExecute(ids, 1000, func(batch interface{}) error {
			return tx.Model(&model.RbacPermission{}).
				Where("id IN ?", batch.([]int64)).
				Updates(updates).Error
		})
	})
}
