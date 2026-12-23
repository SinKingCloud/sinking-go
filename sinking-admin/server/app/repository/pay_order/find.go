package pay_order

import (
	"errors"
	"server/app/enum/order_pay_status"
	"server/app/enum/order_status"
	"server/app/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/plugin/dbresolver"
)

// FindById 根据ID查询记录
func (r *Repository) FindById(id int64) (*model.PayOrder, error) {
	var data *model.PayOrder
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.PayOrder{}).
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

// CheckChannelHasUnPayOrder 根据通道ID判断是否存在未过期且未支付订单
func (r *Repository) CheckChannelHasUnPayOrder(channelId int64) (bool, error) {
	if channelId <= 0 {
		return false, nil
	}
	var data *model.PayOrder
	err := r.Database.Db.Clauses(dbresolver.Write).Model(&model.PayOrder{}).
		Select("id").
		Where(
			"channel_id = ? AND status = ? AND expired_time > ?",
			channelId,
			order_status.UnPay,
			time.Now().Format("2006-01-02 15:04:05"),
		).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return data != nil && data.Id > 0, nil
}

// FindExpiredUnPayIds 仅锁定本批候选订单，跳过其他节点正在处理的订单，并复查是否仍未支付。
func (r *Repository) FindExpiredUnPayIds(expiredTime string, limit int, tx *gorm.DB) ([]int64, error) {
	if limit <= 0 {
		return []int64{}, nil
	}
	query := tx.Model(&model.PayOrder{}).
		Where("status = ? AND pay_status = ? AND expired_time <= ?", order_status.UnPay, order_pay_status.UnPay, expiredTime).
		Session(&gorm.Session{})
	var candidates []int64
	err := query.Order("id asc").Limit(limit).Pluck("id", &candidates).Error
	if err != nil || len(candidates) == 0 {
		return nil, err
	}
	var ids []int64
	err = query.Where("id IN ?", candidates).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Pluck("id", &ids).Error
	return ids, err
}
