package task

import (
	"errors"
	"server/app/constant"
	"server/app/enum/task_concurrent"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	"server/app/model"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// Create 创建任务
func (s *service) Create(data *model.Task) (err error) {
	if data == nil {
		return errors.New("参数错误")
	}
	if _, ok := task_type.Map()[data.Type]; !ok {
		return errors.New("任务类型不合法")
	}
	if _, ok := task_status.Map()[data.Status]; !ok {
		return errors.New("任务状态不合法")
	}
	if _, ok := task_concurrent.Map()[data.Concurrent]; !ok {
		return errors.New("并发配置不合法")
	}
	if strings.TrimSpace(data.Name) == "" {
		return errors.New("任务名称不能为空")
	}
	if strings.TrimSpace(data.Script) == "" {
		return errors.New("任务内容不能为空")
	}
	if strings.TrimSpace(data.Spec) == "" {
		return errors.New("任务表达式不能为空")
	}
	if err = s.cron.Validate(data.Spec); err != nil {
		return err
	}
	err = s.repositoryTask.Create(data)
	if err != nil || data.Id <= 0 {
		return errors.New("任务创建失败")
	}
	s.notify()
	return nil
}

// DeleteByIds 删除任务
func (s *service) DeleteByIds(ids []int64) error {
	if len(ids) <= 0 {
		return errors.New("删除数据不能为空")
	}
	err := s.database.Transaction(func(tx *gorm.DB) error {
		err := s.repositoryTask.DeleteByIds(ids, tx)
		if err != nil {
			return errors.Join(errors.New("删除任务数据失败"), err)
		}
		err = s.repositoryTaskLog.DeleteByTaskIds(ids, tx)
		if err != nil {
			return errors.Join(errors.New("删除日志数据失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	var keys []string
	for _, v := range ids {
		keys = append(keys, constant.CacheNameWithTaskInfo+strconv.FormatInt(v, 10))
	}
	s.cache.Delete(keys...)
	s.notify()
	return nil
}
