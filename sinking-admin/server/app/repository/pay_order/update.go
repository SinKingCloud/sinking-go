package pay_order

import (
	"server/app/model"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UpdateById 根据 id 更新
func (r *Repository) UpdateById(id int64, data *UpdateOrder, tx ...*gorm.DB) error {
	if id <= 0 || data == nil {
		return nil
	}
	updates := make(map[string]interface{})
	if data.Status != nil {
		updates["status"] = *data.Status
	}
	if data.TradeNo != nil {
		updates["trade_no"] = *data.TradeNo
	}
	if data.PayAmount != nil {
		updates["pay_amount"] = *data.PayAmount
	}
	if data.RefundAmount != nil {
		updates["refund_amount"] = *data.RefundAmount
	}
	if data.PayStatus != nil {
		updates["pay_status"] = *data.PayStatus
	}
	if data.PayType != nil {
		updates["pay_type"] = *data.PayType
	}
	if data.PayTime != nil {
		updates["pay_time"] = *data.PayTime
	}
	if data.CompleteTime != nil {
		updates["complete_time"] = *data.CompleteTime
	}
	if len(updates) == 0 {
		return nil
	}
	updates["update_time"] = str.DateTime(time.Now())
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	result := db.Model(&model.PayOrder{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	// MySQL 更新值未变化时也返回 0，复查订单是否已被清理。
	if result.RowsAffected == 0 {
		return db.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").
			Where("id = ?", id).
			Take(&model.PayOrder{}).Error
	}
	return nil
}
