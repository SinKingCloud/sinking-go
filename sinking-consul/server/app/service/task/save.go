package task

import (
	"log"
	"time"
)

// runSave 定时保存数据
func (s *service) runSave() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.save()
		}
	}
}

func (s *service) save() {
	if s.nodeService != nil {
		if err := s.nodeService.Save(); err != nil {
			log.Printf("保存节点状态失败: %v", err)
		}
	}
	if s.clusterService != nil {
		if err := s.clusterService.Save(); err != nil {
			log.Printf("保存集群状态失败: %v", err)
		}
	}
}
