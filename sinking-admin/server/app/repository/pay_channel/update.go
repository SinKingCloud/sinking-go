package pay_channel

import (
	"server/app/model"
	"server/app/util/str"
	"time"
)

// UpdateById 根据 id 更新
func (r *Repository) UpdateById(id int64, data *UpdateChannel) error {
	if data == nil {
		return nil
	}
	updates := make(map[string]interface{})
	if data.Type != nil {
		updates["type"] = *data.Type
	}
	if data.Plugin != nil {
		updates["plugin"] = *data.Plugin
	}
	if data.Name != nil {
		updates["name"] = *data.Name
	}
	if data.Config != nil {
		updates["config"] = *data.Config
	}
	if data.Status != nil {
		updates["status"] = *data.Status
	}
	if len(updates) == 0 {
		return nil
	}
	updates["update_time"] = str.DateTime(time.Now())
	return r.Database.Db.Model(&model.PayChannel{}).Where("id = ?", id).Updates(updates).Error
}
