package admin

import (
	"server/app/model"

	"gorm.io/gorm"
)

// DeleteById 根据ID删除管理员数据
func (r *Repository) DeleteById(id int64, tx ...*gorm.DB) error {
	if id <= 0 {
		return nil
	}
	execute := func(db *gorm.DB) error {
		return db.
			Where("id = ?", id).
			Delete(&model.Admin{}).Error
	}
	if len(tx) > 0 && tx[0] != nil {
		return execute(tx[0])
	}
	return execute(r.Database.Db)
}
