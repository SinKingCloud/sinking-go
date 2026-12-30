package task

import "time"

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
		_ = s.nodeService.Save()
	}
	if s.clusterService != nil {
		_ = s.clusterService.Save()
	}
}
