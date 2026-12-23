package redis

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// 更新成员时清理过期记录。设置有效期的集合在最后一个成员停止续期后自动删除。
var touchMember = redis.NewScript(`
	redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", ARGV[1])
	redis.call("ZADD", KEYS[1], ARGV[2], ARGV[3])
	if tonumber(ARGV[4]) > 0 then
		redis.call("PEXPIRE", KEYS[1], ARGV[4])
	end
	return 1
`)

// TouchMember 更新成员分数并清理分数小于等于 expired 的成员，ttl 为集合有效期（毫秒）。
func (c *Client) TouchMember(key, member string, score, expired, ttl int64) error {
	return touchMember.Run(context.Background(), c.client, []string{key}, expired, score, member, ttl).Err()
}

// RemoveMember 移除指定成员。
func (c *Client) RemoveMember(key, member string) error {
	return c.client.ZRem(context.Background(), key, member).Err()
}

// MembersAfter 查询分数大于指定值的成员。
func (c *Client) MembersAfter(key string, score int64) ([]string, error) {
	return c.client.ZRangeByScore(context.Background(), key, &redis.ZRangeBy{
		Min: "(" + strconv.FormatInt(score, 10),
		Max: "+inf",
	}).Result()
}

// CountMembers 统计分数不小于指定值的成员数量。
func (c *Client) CountMembers(key string, minScore int64) int {
	return int(c.client.ZCount(context.Background(), key, strconv.FormatInt(minScore, 10), "+inf").Val())
}
