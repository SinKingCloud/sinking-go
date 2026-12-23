package task

import (
	"errors"
	"server/app/enum/task_concurrent"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	"server/app/model"
	queueReload "server/app/queue/reload"
	queueTask "server/app/queue/task"
	"server/global"
	"sort"
	"strconv"
	"time"
)

// Start 启动计划任务
func (s *service) Start() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed.Load() || s.started {
		return nil
	}
	s.handlerLock.RLock()
	tasks := make([]*model.Task, 0, len(s.handlers))
	for script, method := range s.handlers {
		if method.Id <= 0 {
			continue
		}
		tasks = append(tasks, &model.Task{
			Id:         method.Id,
			Type:       task_type.Method,
			Name:       method.Name,
			Spec:       method.Spec,
			Script:     script,
			Concurrent: task_concurrent.Disable,
			Status:     task_status.Running,
		})
	}
	s.handlerLock.RUnlock()
	if len(tasks) > 0 {
		// 多个节点同时启动时按相同顺序写入，避免按 map 的随机顺序获取行锁。
		sort.Slice(tasks, func(i, j int) bool { return tasks[i].Id < tasks[j].Id })
		if err := s.repositoryTask.CreateDefaults(tasks); err != nil {
			return errors.Join(errors.New("初始化计划任务失败"), err)
		}
	}
	s.logQueue.SetConsumer(s.consumeLogMessage)
	s.reloadQueue.SetConsumer(func(_ *queueReload.Message) error {
		return s.ReloadAll()
	})
	if err := s.ReloadAll(); err != nil {
		return err
	}
	// Redis 广播断线时可能错过通知，各节点每分钟对照数据库恢复本地调度。
	err := s.cron.AddFunc("reload", "@every 1m", time.Time{}, func(_ time.Time) {
		if err := s.ReloadAll(); err != nil {
			global.App.Log.Println(err)
		}
	})
	if err != nil {
		return err
	}
	s.taskQueue.SetConsumer(s.consumeTaskMessage)
	s.cron.Start()
	s.started = true
	return nil
}

// Close 停止调度，已开始执行的任务由队列等待处理和确认完成。
func (s *service) Close() {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed.Swap(true) {
		return
	}
	s.cron.Stop()
}

// ReloadAll 以数据库为准增量更新调度，重载通知乱序到达时仍能应用最新配置。
func (s *service) ReloadAll() error {
	s.taskLock.Lock()
	defer s.taskLock.Unlock()
	if s.closed.Load() {
		return nil
	}

	list, err := s.repositoryTask.SelectSchedules()
	if err != nil {
		return errors.Join(errors.New("获取任务数据失败"), err)
	}
	entries := make(map[int64]string, len(list))
	for _, info := range list {
		if info == nil || info.Id <= 0 {
			continue
		}
		id, spec := info.Id, info.Spec
		if old, ok := s.entries[id]; !ok || old != spec {
			err = s.cron.AddFunc(strconv.FormatInt(id, 10), spec, time.Time(info.CreateTime), func(at time.Time) {
				s.dispatch(id, spec, at)
			})
			if err != nil {
				s.log(id, "载入任务失败", err.Error())
				continue
			}
		}
		entries[id] = spec
	}
	for id := range s.entries {
		if _, ok := entries[id]; !ok {
			s.cron.Remove(strconv.FormatInt(id, 10))
		}
	}
	s.entries = entries
	return nil
}

// dispatch 同一时刻的新旧表达式分别投递，消费时校验最新表达式并按同一执行编号去重。
func (s *service) dispatch(id int64, spec string, at time.Time) {
	if s.closed.Load() {
		return
	}
	runId := strconv.FormatInt(id, 10) + ":" + strconv.FormatInt(at.Unix(), 10)
	message := &queueTask.Message{Id: id, Spec: spec, RunId: runId}
	if err := s.taskQueue.Dispatch(message); err != nil {
		s.log(id, "投递任务失败", err.Error())
	}
}
