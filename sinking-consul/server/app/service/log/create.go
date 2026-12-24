package log

import (
	"time"

	"server/app/enum/log_type"
	"server/app/model"
	"server/global"
)

// Create 插入数据
func (s *service) Create(ip string, types int, title string, content string) {
	if _, ok := log_type.Map()[types]; !ok {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return
	}
	// 队列满时等待写入，避免丢弃操作日志。
	s.queue <- &model.Log{
		Type:    types,
		Ip:      ip,
		Title:   title,
		Content: content,
	}
}

// writeLoop 按批次或间隔写入日志
func (s *service) writeLoop() {
	defer close(s.done)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]*model.Log, 0, batchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := s.repositoryLog.CreateBatch(batch); err != nil {
			global.App.Log.Printf("批量写入 %d 条操作日志失败: %v", len(batch), err)
		}
		clear(batch)
		batch = batch[:0]
	}
	for {
		select {
		case data, ok := <-s.queue:
			if !ok {
				flush()
				return
			}
			batch = append(batch, data)
			if len(batch) == batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
