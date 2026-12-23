package task

import (
	"context"
	"fmt"
	"runtime"
	"sync"

	serviceCluster "server/app/service/cluster"
	serviceNode "server/app/service/node"
	"server/app/util/queue"
)

// Service 定时任务服务接口
type Service interface {
	Start() error
	Close()
}

type service struct {
	clusterService serviceCluster.Service
	nodeService    serviceNode.Service
	queue          *queue.UnicastClient[syncTask]
	mu             sync.Mutex
	ctx            context.Context
	cancel         context.CancelFunc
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
func (s *service) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.cancel != nil {
		return nil
	}
	client, err := queue.RegisterMemoryUnicast("sync", 1, runtime.NumCPU(), s.exec)
	if err != nil {
		return fmt.Errorf("启动集群同步队列失败: %w", err)
	}
	s.queue = client
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.workers.Go(s.runSync)
	s.workers.Go(s.runSave)
	return nil
}

// Close 取消定时任务和远端拉取，等待队列完成本地合并后保存最后一批变更。
func (s *service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.cancel != nil {
		s.cancel()
		s.workers.Wait()
		_ = s.queue.Stop()
	}
	s.save()
}
