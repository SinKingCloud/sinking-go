package socket

import (
	"context"
	"strconv"
	"strings"
	"time"

	"server/app/constant"

	"github.com/redis/go-redis/v9"
)

// 每条连接独立续期。先清理异常断开的成员，再更新当前成员及整个会话的过期时间。
var bindScript = redis.NewScript(`
	redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", ARGV[1])
	redis.call("ZADD", KEYS[1], ARGV[2], ARGV[3])
	return redis.call("PEXPIRE", KEYS[1], ARGV[4])
`)

// Bind 登记或续期当前连接
func (s *Queue) Bind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	now := time.Now().UnixMilli()
	ttl := constant.CacheTimeWithSocketRoutes.Milliseconds()
	return bindScript.Run(context.Background(), s.redis, []string{key}, now, now+ttl, s.node+"|"+connectionId, ttl).Err()
}

// Unbind 旧连接关闭时只删除自己的路由
func (s *Queue) Unbind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	return s.redis.ZRem(context.Background(), key, s.node+"|"+connectionId).Err()
}

// getNodes 获取会话所有未过期连接所在的节点
func (s *Queue) getNodes(group string, id string) (map[string]struct{}, error) {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	members, err := s.redis.ZRangeByScore(context.Background(), key, &redis.ZRangeBy{
		Min: "(" + strconv.FormatInt(time.Now().UnixMilli(), 10),
		Max: "+inf",
	}).Result()
	if err != nil || len(members) == 0 {
		return nil, err
	}
	nodes := make(map[string]struct{}, len(members))
	for _, member := range members {
		if node, _, ok := strings.Cut(member, "|"); ok && node != "" {
			nodes[node] = struct{}{}
		}
	}
	return nodes, nil
}
