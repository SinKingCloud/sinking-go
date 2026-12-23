package user_message

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
)

// FindByIdAndUserId 根据消息ID和用户ID查询消息详情
func (r *Repository) FindByIdAndUserId(id int64, userId int64) (*model.UserMessage, error) {
	var data *model.UserMessage
	err := r.Database.Db.
		Model(&model.UserMessage{}).
		Where("id = ? AND user_id = ?", id, userId).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}
