package user_message

import (
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Create 创建消息
func (r *Repository) Create(data *model.UserMessage) error {
	return r.Database.Db.Create(data).Error
}

// Creates 批量创建消息
func (r *Repository) Creates(data []*model.UserMessage, tx ...*gorm.DB) error {
	if len(data) == 0 {
		return nil
	}
	execute := func(db *gorm.DB) error {
		return r.Database.BatchExecute(data, 1000, func(batch interface{}) error {
			return db.Clauses(clause.OnConflict{DoNothing: true}).Create(batch.([]*model.UserMessage)).Error
		})
	}
	if len(tx) > 0 && tx[0] != nil {
		return execute(tx[0])
	}
	return r.Database.Transaction(func(tx *gorm.DB) error {
		return execute(tx)
	})
}
