package queue

import (
	queueLog "server/app/queue/log"
	queueMessage "server/app/queue/message"
	queueReload "server/app/queue/reload"
	queueSocket "server/app/queue/socket"
	queueTask "server/app/queue/task"
	queueUserLog "server/app/queue/user_log"
	"server/app/util/queue"
	"sync"
)

var (
	UserLog *queue.UnicastClient[*queueUserLog.Task]
	Message *queue.UnicastClient[*queueMessage.Task]
	Socket  *queueSocket.Queue
	Task    *queue.UnicastClient[*queueTask.Message]
	Log     *queue.UnicastClient[*queueLog.Message]
	Reload  *queue.BroadcastClient[*queueReload.Message]
)

// Init 初始化消息队列
func Init() (err error) {
	defer func() {
		if err != nil {
			Close()
		}
	}()
	if UserLog, err = queueUserLog.Register(); err != nil {
		return err
	}
	if Message, err = queueMessage.Register(); err != nil {
		return err
	}
	if Socket, err = queueSocket.Register(); err != nil {
		return err
	}
	if Task, err = queueTask.Register(); err != nil {
		return err
	}
	if Log, err = queueLog.Register(); err != nil {
		return err
	}
	Reload, err = queueReload.Register()
	return err
}

// Close 分别等待站内信和任务消费完成，再关闭它们依赖的推送和日志队列。
func Close() {
	var wg sync.WaitGroup
	wg.Go(func() {
		if UserLog != nil {
			_ = UserLog.Stop()
		}
	})
	wg.Go(func() {
		if Message != nil {
			_ = Message.Stop()
		}
		if Socket != nil {
			Socket.Close()
		}
	})
	wg.Go(func() {
		if Reload != nil {
			_ = Reload.Stop()
		}
		if Task != nil {
			_ = Task.Stop()
		}
		if Log != nil {
			_ = Log.Stop()
		}
	})
	wg.Wait()
	queue.CloseNats()
}
