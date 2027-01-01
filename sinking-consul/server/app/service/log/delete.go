package log

import (
	"errors"
	"time"
)

// Clear 分批清理保留期之前的操作日志。
func (s *service) Clear(day int) (int64, error) {
	if day < 1 {
		return 0, errors.New("保留天数必须为正整数")
	}
	const limit = 10000
	before := time.Now().AddDate(0, 0, -day)
	var total int64
	for {
		count, err := s.repositoryLog.DeleteBefore(before, limit)
		if err != nil {
			return total, err
		}
		total += count
		if count < limit {
			return total, nil
		}
	}
}
