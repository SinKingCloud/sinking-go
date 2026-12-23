package redis

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// 续期和释放都要原子校验持有者，避免旧任务操作其他节点重新获取的锁。
var (
	renewScript = redis.NewScript(`
		if redis.call("GET", KEYS[1]) == ARGV[1] then
			return redis.call("PEXPIRE", KEYS[1], ARGV[2])
		end
		return 0
	`)
	unlockScript = redis.NewScript(`
		if redis.call("GET", KEYS[1]) == ARGV[1] then
			return redis.call("DEL", KEYS[1])
		end
		return 0
	`)
)

// Lock 尝试获取分布式锁，成功后自动续期，调用方需 defer unlock()。
func (c *Client) Lock(key string, ttl int64) (unlock func(), ok bool) {
	token := rand.Text()
	if !c.SetNxWithExpire(key, token, ttl) {
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	var renewal sync.WaitGroup
	renewal.Go(func() { c.renew(ctx, key, token, ttl) })
	return sync.OnceFunc(func() {
		cancel()
		renewal.Wait()
		_ = unlockScript.Run(context.Background(), c.client, []string{key}, token).Err()
	}), true
}

// renew 定期续期，持有者改变或任务结束后停止。
func (c *Client) renew(ctx context.Context, key string, token string, ttl int64) {
	ticker := time.NewTicker(time.Duration(ttl) * time.Millisecond / 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			result, err := renewScript.Run(ctx, c.client, []string{key}, token, ttl).Int()
			if errors.Is(err, redis.ErrClosed) || (err == nil && result == 0) {
				return
			}
		}
	}
}

// IsLock 是否已加锁
func (c *Client) IsLock(key string) bool {
	return c.client.Exists(context.Background(), key).Val() > 0
}
