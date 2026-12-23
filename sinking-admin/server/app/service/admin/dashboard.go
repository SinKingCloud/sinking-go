package admin

import (
	"context"
	"crypto/rand"
	"log"
	"server/app/constant"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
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
	ctx := context.Background()
	node := rand.Text()
	heartbeat := func() {
		now := time.Now().Unix()
		_, err := s.client.Pipelined(ctx, func(p redis.Pipeliner) error {
			p.ZAdd(ctx, nodes, redis.Z{Score: float64(now), Member: node})
			p.ZRemRangeByScore(ctx, nodes, "-inf", strconv.FormatInt(now-30, 10))
			return nil
		})
		if err != nil {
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
				if err := s.client.ZRem(ctx, nodes, node).Err(); err != nil {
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
	n := int(s.client.ZCount(context.Background(), nodes, strconv.FormatInt(time.Now().Unix()-30, 10), "+inf").Val())
	data := make(map[string]int)
	for _, name := range []string{constant.ServiceGateway, constant.ServiceAdmin, constant.ServiceAuth, constant.ServiceUser, constant.ServiceSocket, constant.ServiceCron, constant.ServiceStorage, constant.ServicePay} {
		data[name] = n
	}
	return data
}
