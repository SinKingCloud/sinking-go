package task

import (
	"errors"
	"server/app/constant"
	"server/app/enum/task_concurrent"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	repositoryTask "server/app/repository/task"
	"strconv"
)

// UpdateById 通过ID更新
func (s *service) UpdateById(id int64, data *repositoryTask.UpdateTask) error {
	if id <= 0 || data == nil {
		return errors.New("更新数据不能为空")
	}
	if data.Type != nil {
		if _, ok := task_type.Map()[*data.Type]; !ok {
			return errors.New("任务类型不合法")
		}
	}
	if data.Status != nil {
		if _, ok := task_status.Map()[*data.Status]; !ok {
			return errors.New("任务状态不合法")
		}
	}
	if data.Concurrent != nil {
		if _, ok := task_concurrent.Map()[*data.Concurrent]; !ok {
			return errors.New("并发配置不合法")
		}
	}
	if data.Name != nil {
		if *data.Name == "" {
			return errors.New("任务名称不合法")
		}
	}
	if data.Script != nil {
		if *data.Script == "" {
			return errors.New("任务内容不合法")
		}
	}
	if data.Spec != nil {
		value := *data.Spec
		if value == "" {
			return errors.New("任务表达式不合法")
		}
		if err := s.cron.Validate(value); err != nil {
			return err
		}
	}
	err := s.repositoryTask.UpdateById(id, data)
	if err != nil {
		return errors.Join(errors.New("修改任务失败"), err)
	}
	s.cache.Delete(constant.CacheNameWithTaskInfo + strconv.FormatInt(id, 10))
	s.notify()
	return nil
}
