package task_log

import (
	"server/app/model"
	"server/app/util/page"
)

// Select 查询数据
func (r *Repository) Select(where *SelectLog, queryPage *page.Query) (*page.Result[*model.TaskLog], error) {
	query := r.Database.Db.Model(&model.TaskLog{})
	if where != nil {
		if where.TaskId != nil {
			query = query.Where("task_id = ?", *where.TaskId)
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
