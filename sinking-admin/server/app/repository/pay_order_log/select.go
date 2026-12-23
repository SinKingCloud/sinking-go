package pay_order_log

import (
	"server/app/model"
	"server/app/util/page"
)

// Select 查询数据
func (r *Repository) Select(where *SelectOrderLog, queryPage *page.Query) (*page.Result[*OrderLog], error) {
	query := r.Database.Db.Model(&model.PayOrderLog{})
	if where != nil {
		if where.OrderId != nil {
			query = query.Where("order_id = ?", *where.OrderId)
		}
		if where.OperatorId != nil {
			query = query.Where("operator_id = ?", *where.OperatorId)
		}
		if where.OperatorType != nil {
			query = query.Where("operator_type = ?", *where.OperatorType)
		}
		if where.Type != nil {
			query = query.Where("type = ?", *where.Type)
		}
		if where.CreateTimeStart != nil {
			query = query.Where("create_time >= ?", *where.CreateTimeStart)
		}
		if where.CreateTimeEnd != nil {
			query = query.Where("create_time <= ?", *where.CreateTimeEnd)
		}
	}
	return r.Repository.SelectPage(query, queryPage)
}
