package admin

import (
	"server/app/constant"
	"strconv"
	"time"
)

// lockUser 按管理员 ID 加锁，短暂等待其他节点完成写入。
func (s *service) lockUser(userId int64) (func(), bool) {
	key := constant.LockUserOperate + strconv.FormatInt(userId, 10)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if unlock, ok := s.cache.Lock(key, constant.LockTimeUserOperate); ok {
			return unlock, true
		}
		if time.Now().After(deadline) {
			return nil, false
		}
		time.Sleep(20 * time.Millisecond)
	}
}
