package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// 入队和去重标记在同一脚本内完成，写入失败时不留下标记。
var dispatchScript = redis.NewScript(`
	if redis.call("EXISTS", KEYS[2]) == 1 then
		return 0
	end
	redis.call("XADD", KEYS[1], "*", "body", ARGV[1])
	redis.call("SET", KEYS[2], "1", "PX", ARGV[2])
	return 1
`)

// AddStream 写入消息，同一标记在有效期内只写入一次。
func (c *Client) AddStream(stream, key string, body []byte, ttl int64) error {
	return dispatchScript.Run(context.Background(), c.client, []string{stream, key}, body, ttl).Err()
}

// SetNX 仅当标记不存在时写入，过期时间为毫秒，不自动续期。
func (c *Client) SetNX(key, value string, ttl int64) (bool, error) {
	return c.client.SetNX(context.Background(), key, value, time.Duration(ttl)*time.Millisecond).Result()
}
