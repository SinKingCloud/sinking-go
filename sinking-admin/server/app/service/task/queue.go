package task

import (
	"context"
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

// consumeTaskMessage 只重试调度错误。脚本与本地方法可能产生不可撤销的操作，执行失败只记日志。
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
		deadline := time.Now().Add(time.Hour)
		unlock, ok := s.cache.Lock(key, constant.LockTimeTask)
		waited := !ok
		for !ok {
			if time.Now().After(deadline) {
				s.log(info.Id, "等待任务执行超时")
				return nil
			}
			select {
			case <-s.taskQueue.Done():
				// 仍在等锁的任务保留在 Redis Stream 中，交给其他节点接管。
				return context.Canceled
			case <-time.After(time.Second):
				unlock, ok = s.cache.Lock(key, constant.LockTimeTask)
			}
		}
		defer unlock()
		if waited {
			// 等锁时仅重试 Redis，拿到锁后再读取一次最新的任务配置。
			info, err = s.loadTask(message)
			if err != nil || info == nil {
				return err
			}
		}
	}
	// 关闭时还没进入业务逻辑的任务留在流中，不能写入执行标记。
	select {
	case <-s.taskQueue.Done():
		return context.Canceled
	default:
	}
	// 同一消息被重新投递时，即使允许任务并发也不重复运行。
	key := constant.LockTask + "Run_" + message.RunId
	if !s.cache.SetNxWithExpire(key, "1", time.Hour.Milliseconds()) {
		if _, exists := s.cache.Get(key); exists {
			return nil
		}
		return errors.New("获取计划任务执行标记失败")
	}
	s.execute(info)
	return nil
}
