package task

import (
	"server/app/model"
	repositoryTaskLog "server/app/repository/task_log"
	"server/app/util/page"
)

// SelectLog 查询数据
func (s *service) SelectLog(id int64, query *page.Query) (*page.Result[*model.TaskLog], error) {
	where := &repositoryTaskLog.SelectLog{
		TaskId: &id,
	}
	return s.repositoryTaskLog.Select(where, query)
}
