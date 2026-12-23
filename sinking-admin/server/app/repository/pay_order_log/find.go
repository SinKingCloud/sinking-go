package pay_order_log

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
)

// FindById 根据ID查询记录
func (r *Repository) FindById(id int64) (*model.PayOrderLog, error) {
	var data *model.PayOrderLog
	err := r.Database.Db.
		Model(&model.PayOrderLog{}).
		Where("id = ?", id).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}
