package task

import (
	"server/app/model"
	queueLog "server/app/queue/log"
	queueReload "server/app/queue/reload"
	queueTask "server/app/queue/task"
	repositoryTask "server/app/repository/task"
	repositoryTaskLog "server/app/repository/task_log"
	"server/app/util/cache"
	"server/app/util/cron"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/queue"
	"sync"
	"sync/atomic"
)

// Service 计划任务服务接口
type Service interface {
	Register(script string, method Method)                                                                  // 注册任务方法
	Start() error                                                                                           // 启动计划任务
	Close()                                                                                                 // 停止计划任务
	SelectLog(id int64, query *page.Query) (*page.Result[*model.TaskLog], error)                            // 查询任务日志
	FindById(id int64, refresh bool) (*model.Task, error)                                                   // 获取任务详情
	Select(where *repositoryTask.SelectTask, query *page.Query) (*page.Result[*repositoryTask.Task], error) // 获取任务列表
	Create(data *model.Task) error                                                                          // 创建任务
	DeleteByIds(ids []int64) error                                                                          // 删除任务及日志
	UpdateById(id int64, data *repositoryTask.UpdateTask) error                                             // 修改任务
	Run(id int64) error                                                                                     // 手动执行任务
	ReloadAll() error                                                                                       // 重载计划任务
}

// service 注入结构
type service struct {
	repositoryTaskLog repositoryTaskLog.Interface
	repositoryTask    repositoryTask.Interface
	database          *database.Database
	cache             cache.Interface
	taskQueue         *queue.UnicastClient[*queueTask.Message]
	logQueue          *queue.UnicastClient[*queueLog.Message]
	reloadQueue       *queue.BroadcastClient[*queueReload.Message]
	handlerLock       sync.RWMutex
	handlers          map[string]Method
	cron              *cron.Cron
	entries           map[int64]string
	taskLock          sync.Mutex
	lifecycle         sync.Mutex
	started           bool
	closed            atomic.Bool
}

// NewService 实例化service
func NewService(repositoryTaskLog repositoryTaskLog.Interface, repositoryTask repositoryTask.Interface, cache cache.Interface, database *database.Database, taskQueue *queue.UnicastClient[*queueTask.Message], reloadQueue *queue.BroadcastClient[*queueReload.Message], logQueue *queue.UnicastClient[*queueLog.Message]) Service {
	return &service{
		repositoryTaskLog: repositoryTaskLog,
		repositoryTask:    repositoryTask,
		database:          database,
		cache:             cache,
		taskQueue:         taskQueue,
		reloadQueue:       reloadQueue,
		logQueue:          logQueue,
		handlers:          make(map[string]Method),
		cron:              cron.New(),
		entries:           make(map[int64]string),
	}
}
