package task

import (
	"errors"
	"server/app/enum/task_concurrent"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	repositoryTask "server/app/repository/task"
	"server/app/util/page"
)

// Select 查询任务列表
func (s *service) Select(where *repositoryTask.SelectTask, query *page.Query) (*page.Result[*repositoryTask.Task], error) {
	if where != nil && where.Status != nil {
		if _, ok := task_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	if where != nil && where.Type != nil {
		if _, ok := task_type.Map()[*where.Type]; !ok {
			return nil, errors.New("类型参数不合法")
		}
	}
	if where != nil && where.Concurrent != nil {
		if _, ok := task_concurrent.Map()[*where.Concurrent]; !ok {
			return nil, errors.New("并发参数不合法")
		}
	}
	return s.repositoryTask.Select(where, query)
}
