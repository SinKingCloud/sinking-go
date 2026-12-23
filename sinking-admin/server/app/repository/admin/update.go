package admin

import (
	"server/app/model"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UpdateById 根据ID更新管理员
func (r *Repository) UpdateById(id int64, data *UpdateAdmin, tx ...*gorm.DB) error {
	if data == nil {
		return nil
	}
	updates := make(map[string]interface{})
	if data.Account != nil {
		updates["account"] = *data.Account
	}
	if data.Phone != nil {
		updates["phone"] = *data.Phone
	}
	if data.Email != nil {
		updates["email"] = *data.Email
	}
	if data.Password != nil {
		updates["password"] = *data.Password
	}
	if data.Avatar != nil {
		updates["avatar"] = *data.Avatar
	}
	if data.NickName != nil {
		updates["nick_name"] = *data.NickName
	}
	if data.Status != nil {
		updates["status"] = *data.Status
	}
	if len(updates) == 0 {
		return nil
	}
	updates["update_time"] = str.DateTime(time.Now())
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	return db.Model(&model.Admin{}).Where("id = ?", id).Updates(updates).Error
}
