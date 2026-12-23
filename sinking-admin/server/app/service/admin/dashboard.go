package admin

import (
	"crypto/rand"
	"log"
	"server/global"
	"time"
)

const nodes = "sinking-admin:nodes"

// Start 定时上报实例心跳，异常退出的节点在 30 秒后失效。
func (s *service) Start() {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed || s.stop != nil {
		return
	}
	s.stop = make(chan struct{})
	node := rand.Text()
	heartbeat := func() {
		now := time.Now().Unix()
		if err := global.App.Redis.TouchMember(nodes, node, now, now-30, 0); err != nil {
			log.Println("更新实例心跳失败", err)
		}
	}
	heartbeat()
	s.wg.Go(func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				heartbeat()
			case <-s.stop:
				if err := global.App.Redis.RemoveMember(nodes, node); err != nil {
					log.Println("移除实例心跳失败", err)
				}
				return
			}
		}
	})
}

// Close 移除当前实例
func (s *service) Close() {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.stop != nil {
		close(s.stop)
		s.wg.Wait()
	}
}

// GetServiceCount 每个实例都运行全部模块，沿用原首页统计字段。
func (s *service) GetServiceCount() map[string]int {
	n := global.App.Redis.CountMembers(nodes, time.Now().Unix()-30)
	return map[string]int{
		"gateway": n,
		"auth":    n,
		"socket":  n,
		"cron":    n,
		"pay":     n,
		"storage": n,
		"user":    n,
		"admin":   n,
	}
}
