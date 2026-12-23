package task

import (
	"errors"
	"server/app/constant"
	"server/app/enum/task_concurrent"
	"server/app/model"
	queueLog "server/app/queue/log"
	queueReload "server/app/queue/reload"
	queueTask "server/app/queue/task"
	"server/app/util/str"
	"server/global"
	"strconv"
	"strings"
	"time"
)

// notify 通知各节点重载计划任务
func (s *service) notify() {
	if err := s.reloadQueue.SendBroadcastTask(&queueReload.Message{}); err != nil {
		global.App.Log.Println("广播计划任务变更失败", err)
		if err = s.ReloadAll(); err != nil {
			global.App.Log.Println(err)
		}
	}
}

// log 记录任务日志
func (s *service) log(taskId int64, contents ...string) {
	id, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		global.App.Log.Println("生成任务日志编号失败", err)
		return
	}
	data := &model.TaskLog{
		Id:         id,
		TaskId:     taskId,
		Content:    strings.Join(contents, " "),
		CreateTime: str.DateTime(time.Now()),
	}
	if err := s.logQueue.SendUnicastTask(&queueLog.Message{Log: data}); err != nil {
		if err = s.repositoryTaskLog.Create(data); err != nil {
			global.App.Log.Println("记录计划任务日志失败", err)
		}
	}
}

// consumeLogMessage 消费任务日志消息
func (s *service) consumeLogMessage(message *queueLog.Message) error {
	if message == nil || message.Log == nil {
		return errors.New("消息不能为空")
	}
	return s.repositoryTaskLog.Create(message.Log)
}

// consumeTaskMessage 消费任务执行消息
func (s *service) consumeTaskMessage(message *queueTask.Message) error {
	if message == nil || message.Id <= 0 || message.RunId == "" {
		return errors.New("任务消息不能为空")
	}
	info, err := s.loadTask(message)
	if err != nil || info == nil {
		return err
	}
	if info.Concurrent == task_concurrent.Disable {
		key := constant.LockTask + strconv.FormatInt(info.Id, 10)
		deadline := time.Now().Add(time.Duration(constant.LockTimeTask) * time.Millisecond)
		waited := false
		for !s.cache.Lock(key, constant.LockTimeTask) {
			waited = true
			if time.Now().After(deadline) {
				s.log(info.Id, "等待任务执行超时")
				return nil
			}
			if s.closed.Load() {
				// 消息进入本地队列时已确认，停机时将仍在等锁的任务重新投递。
				if err := s.taskQueue.SendUnicastTask(message); err != nil {
					s.log(info.Id, "停机时重新投递任务失败", err.Error())
					return err
				}
				return nil
			}
			time.Sleep(time.Second)
		}
		defer s.cache.UnLock(key)
		if waited {
			// 等锁时仅重试 Redis，拿到锁后再读取一次最新的任务配置。
			info, err = s.loadTask(message)
			if err != nil || info == nil {
				return err
			}
		}
	}
	// 同一消息被重新投递时，即使允许任务并发也不重复运行。
	if !s.cache.Lock(constant.LockTaskRun+message.RunId, constant.LockTimeTaskRun) {
		return nil
	}
	s.execute(info)
	return nil
}
