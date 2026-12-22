package task

import (
	"runtime"
	"sync"

	serviceCluster "server/app/service/cluster"
	serviceNode "server/app/service/node"
	"server/app/util/queue"
)

// Service 定时任务服务接口
type Service interface {
	Start()
	Close()
}

type service struct {
	clusterService serviceCluster.Service
	nodeService    serviceNode.Service
	queue          *queue.UnicastClient[syncTask]
	mu             sync.Mutex
	stop           chan struct{}
	workers        sync.WaitGroup
	closed         bool
}

// NewService 创建定时任务服务
func NewService(clusterService serviceCluster.Service, nodeService serviceNode.Service) Service {
	return &service{
		clusterService: clusterService,
		nodeService:    nodeService,
	}
}

// Start 启动集群同步和状态保存任务
func (s *service) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.stop != nil {
		return
	}
	client, err := queue.RegisterMemoryUnicast("sync", 1, runtime.NumCPU(), s.exec)
	if err != nil {
		panic(err)
	}
	s.queue = client
	s.stop = make(chan struct{})
	s.workers.Go(s.runSync)
	s.workers.Go(s.runSave)
}

// Close 先停止定时任务，等待队列消费完成后再保存最后一批变更。
func (s *service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.stop != nil {
		close(s.stop)
		s.workers.Wait()
		_ = s.queue.Stop()
	}
	s.save()
}
