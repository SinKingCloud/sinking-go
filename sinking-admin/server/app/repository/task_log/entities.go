package task_log

// SelectLog 任务日志查询条件
type SelectLog struct {
	TaskId          *int64
	CreateTimeStart *string
	CreateTimeEnd   *string
}
