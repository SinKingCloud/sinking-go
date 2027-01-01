package log

import (
	"sync"
	"time"

	"server/app/model"
	"server/app/repository/log"
	"server/app/util/page"
)

const (
	queueSize     = 1024
	batchSize     = 100
	flushInterval = 200 * time.Millisecond
)

// Service 接口
type Service interface {
	Create(ip string, types int, title string, content string)                            //插入数据
	Clear(day int) (int64, error)                                                         //清理操作日志
	Select(where *log.SelectLog, queryPage *page.Query) (*page.Result[*model.Log], error) //查询数据
	Close()                                                                               //等待日志写入完成
}

// service 服务
type service struct {
	repositoryLog log.Interface
	queue         chan *model.Log
	done          chan struct{}
	mu            sync.RWMutex
	closed        bool
}

// NewService 实例化service
func NewService(repositoryLog log.Interface) *service {
	s := &service{
		repositoryLog: repositoryLog,
		queue:         make(chan *model.Log, queueSize),
		done:          make(chan struct{}),
	}
	go s.writeLoop()
	return s
}

// Close 停止接收日志，等待队列写入完成
func (s *service) Close() {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.queue)
	}
	s.mu.Unlock()
	<-s.done
}
