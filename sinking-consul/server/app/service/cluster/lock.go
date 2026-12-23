package cluster

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"server/app/constant"
	"server/app/enum/cluster_status"
	"server/app/model"
)

// SyncDataLock 先阻止新的同步任务，再等待正在执行的任务结束。
func (s *service) SyncDataLock(owner string) error {
	s.syncMu.Lock()
	if s.lockUntil.After(time.Now()) {
		s.syncMu.Unlock()
		return errors.New("系统繁忙,请稍后重试")
	}
	s.lockOwner = owner
	s.lockUntil = time.Now().Add(constant.LockTimeSyncData)
	done := s.syncDone
	s.syncMu.Unlock()
	if done == nil {
		return nil
	}
	select {
	case <-done:
		return nil
	case <-time.After(8 * time.Second):
		return errors.Join(errors.New("等待集群同步超时"), s.SyncDataUnLock(owner))
	}
}

// SyncDataUnLock 只释放当前操作持有的锁。
func (s *service) SyncDataUnLock(owner string) error {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	if s.lockOwner != owner {
		return nil
	}
	s.lockOwner = ""
	s.lockUntil = time.Time{}
	return nil
}

// withLock 同一批节点参与加锁、同步和解锁，等待全部加锁结果后再处理失败。
func (s *service) withLock(change func() error, action string, body func() interface{}) (err error) {
	owner := rand.Text()
	if err = s.SyncDataLock(owner); err != nil {
		return err
	}
	var addresses []string
	s.Each(func(address string, data *model.Cluster) bool {
		if data.Status == cluster_status.Online && address != s.GetLocalAddr() {
			addresses = append(addresses, address)
		}
		return true
	})
	defer func() {
		unlockErr := s.broadcast(addresses, "lock", map[string]interface{}{"status": 1, "owner": owner})
		if unlockErr != nil {
			unlockErr = fmt.Errorf("释放集群锁失败: %w", unlockErr)
		}
		err = errors.Join(err, unlockErr, s.SyncDataUnLock(owner))
	}()
	if err = s.broadcast(addresses, "lock", map[string]interface{}{"status": 0, "owner": owner}); err != nil {
		return fmt.Errorf("获取集群锁失败: %w", err)
	}
	if err = change(); err != nil || len(addresses) == 0 {
		return err
	}
	if err = s.broadcast(addresses, action, body()); err != nil {
		return fmt.Errorf("本地已保存，集群同步失败: %w", err)
	}
	return nil
}

// broadcast 限制集群请求并发数，并按节点收集错误。
func (s *service) broadcast(addresses []string, action string, body interface{}) error {
	if len(addresses) == 0 {
		return nil
	}
	var wg sync.WaitGroup
	limit := make(chan struct{}, 10)
	errs := make([]error, len(addresses))
	for i, address := range addresses {
		limit <- struct{}{}
		wg.Go(func() {
			defer func() { <-limit }()
			// 写入和解锁独立于后台同步任务，等待各节点返回。
			if err := s.request(context.Background(), address, action, body, nil); err != nil {
				errs[i] = fmt.Errorf("集群节点 %s: %w", address, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
