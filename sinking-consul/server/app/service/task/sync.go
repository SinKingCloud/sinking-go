package task

import (
	"context"
	"errors"
	"time"

	"server/app/enum/cluster_status"
	"server/app/model"
	"server/global"
)

type syncTask struct {
	Address  string
	SyncData bool
}

// runSync 启动时立即注册，此后每 10 秒注册一次，每 30 秒同步一次数据。
func (s *service) runSync() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	s.refresh(false)
	for i := 1; ; i++ {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.refresh(i%3 == 0)
		}
	}
}

func (s *service) refresh(syncData bool) {
	if s.ctx.Err() != nil {
		return
	}
	cutoff := time.Now().Add(-time.Minute).Unix()
	if s.nodeService != nil {
		s.nodeService.MarkOfflineBefore(cutoff)
	}
	if s.clusterService == nil {
		return
	}
	s.clusterService.MarkOfflineBefore(cutoff)
	s.clusterService.Each(func(address string, value *model.Cluster) bool {
		if s.ctx.Err() != nil {
			return false
		}
		s.queue.SendUnicastTask(syncTask{Address: address})
		if syncData && value.Status == cluster_status.Online {
			s.queue.SendUnicastTask(syncTask{Address: address, SyncData: true})
		}
		return true
	})
}

// exec 停机时跳过队列中尚未发出的周期请求。
func (s *service) exec(task syncTask) error {
	if s.ctx.Err() != nil {
		return nil
	}
	if task.SyncData {
		if err := s.clusterService.SynchronizeRemoteData(s.ctx, task.Address); err != nil && !errors.Is(err, context.Canceled) {
			global.App.Log.Printf("同步远程集群 %s 数据失败: %v", task.Address, err)
			return err
		}
	} else if err := s.clusterService.RegisterRemoteService(s.ctx, task.Address); err != nil && !errors.Is(err, context.Canceled) {
		global.App.Log.Printf("注册远程集群 %s 失败: %v", task.Address, err)
		return err
	}
	return nil
}
