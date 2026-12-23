package task

import (
	"server/app/enum/task_status"
	"server/app/model"
	"server/app/util/page"

	"gorm.io/plugin/dbresolver"
)

// SelectSchedules 仅加载运行中任务的调度字段
func (r *Repository) SelectSchedules() (list []*model.Task, err error) {
	err = r.Database.Db.Clauses(dbresolver.Write).Model(&model.Task{}).
		Select("id", "spec", "create_time").
		Where("status = ?", task_status.Running).
		Find(&list).Error
	return
}

// Select 查询数据
func (r *Repository) Select(where *SelectTask, queryPage *page.Query) (*page.Result[*Task], error) {
	query := r.Database.Db.Model(&model.Task{})
	if where != nil {
		if where.Type != nil {
			query = query.Where("type = ?", *where.Type)
		}
		if where.Status != nil {
			query = query.Where("status = ?", *where.Status)
		}
		if where.Concurrent != nil {
			query = query.Where("concurrent = ?", *where.Concurrent)
		}
		if where.CreateTimeStart != nil {
			query = query.Where("create_time >= ?", *where.CreateTimeStart)
		}
		if where.CreateTimeEnd != nil {
			query = query.Where("create_time <= ?", *where.CreateTimeEnd)
		}
		if where.UpdateTimeStart != nil {
			query = query.Where("update_time >= ?", *where.UpdateTimeStart)
		}
		if where.UpdateTimeEnd != nil {
			query = query.Where("update_time <= ?", *where.UpdateTimeEnd)
		}
		if where.Name != nil {
			query = query.Where("name LIKE ?", "%"+*where.Name+"%")
		}
	}
	return r.Repository.SelectPage(query, queryPage)
}
