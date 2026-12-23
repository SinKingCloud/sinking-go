package cache

// Interface 缓存接口，过期时间单位为毫秒
type Interface interface {
	Get(key string) (string, bool)
	Take(key string) (string, bool)
	SetWithExpire(key string, value string, ttl int64) bool
	SetNxWithExpire(key string, value string, ttl int64) bool
	SetExpire(key string, ttl int64) bool
	Set(key string, value string) bool
	Remember(key string, fun func() string, ttl int64) string
	Delete(keys ...string) bool
	Lock(key string, ttl int64) (unlock func(), ok bool)
	IsLock(key string) bool
	Inc(key string) int
	Dec(key string) int
}
