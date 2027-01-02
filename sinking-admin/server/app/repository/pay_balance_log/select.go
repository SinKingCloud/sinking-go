package pay_balance_log

import (
	"server/app/model"
	"server/app/util/page"

	"gorm.io/gorm/clause"
)

// Select 查询数据
func (r *Repository) Select(where *SelectBalanceLog, queryPage *page.Query) (*page.Result[*model.PayBalanceLog], error) {
	query := r.Database.Db.Model(&model.PayBalanceLog{})
	if where != nil {
		if where.UserId != nil {
			query = query.Where("user_id = ?", *where.UserId)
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
		if where.Describe != nil {
			query = query.Where(clause.Like{Column: "describe", Value: "%" + *where.Describe + "%"})
		}
	}
	return r.Repository.SelectPage(query, queryPage)
}
