# cache 进程内缓存与互斥锁

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/cache)

使用 `server/app/util/cache` 中的 `cache.Interface` 缓存任意 Go 值，或让同一进程内的调用互斥。[bootstrap.LoadCache](../../../../sinking-consul/server/bootstrap/cache.go) 创建 `global.App.Cache`，默认有效期 1 小时，每分钟清理一次。不同实例、不同进程之间互不共享，重启后数据丢失。

## 创建与读写

`cache.NewCache(defaultExpiration, cleanupInterval time.Duration) *Cache` 创建独立实例。两个参数及各方法的有效期都用 **`time.Duration`**，例如 `30 * time.Second`。手动创建的实例用完后调用 `Close()`，应用共享实例由 [bootstrap.Close](../../../../sinking-consul/server/bootstrap/bootstrap.go) 关闭。

| 方法 | 行为 |
| --- | --- |
| `Get(key) interface{}` | 键不存在或已过期时返回 nil。读取时使用类型断言。 |
| `Set(key, value)` | 覆盖值并使用默认有效期。构造时默认有效期设为 0 表示默认不过期。 |
| `SetWithExpire(key, value, expiration)` | 指定有效期，0 沿用默认值，负值表示不过期。 |
| `Delete(key)` | 删除单个缓存项，不影响同名锁。 |
| `Remember(key, fn, expiration) interface{}` | 未命中时调用 `fn func() interface{}`，存储并返回结果。有效期规则同 `SetWithExpire`。 |

`Remember` 会缓存 nil，后续命中该条目时会直接返回 nil。若加载可能失败，可自行先 `Get`，仅在加载成功时调用 `SetWithExpire`。缓存中的指针、切片和 map 仍指向原数据，调用方需自行处理并发修改。

## 示例

[集群服务](../../../../sinking-consul/server/app/service/cluster/business.go) 用 `Remember` 缓存本机地址。以下函数接受共享缓存和地址解析函数，命中时直接返回地址。

```go
package example

import (
	"errors"
	"time"

	"server/app/util/cache"
)

func LocalAddress(c cache.Interface, resolve func() string) (string, error) {
	value := c.Remember("demo:local-address", func() interface{} {
		return resolve()
	}, 10*time.Minute)
	addr, ok := value.(string)
	if !ok {
		return "", errors.New("本机地址缓存类型错误")
	}
	return addr, nil
}

func CreateNode(c cache.Interface, address string, create func() error) error {
	key := "demo:node:create:" + address
	if !c.Lock(key, time.Minute) {
		return errors.New("正在创建该节点")
	}
	defer c.UnLock(key)
	return create()
}
```

## 锁与清理

- 并发未命中可能触发多次 `Remember` 回调。需要互斥时，直接检查 `Lock(key, expiration) bool` 的返回值，成功后再安排 `defer c.UnLock(key)`，参考 [创建节点](../../../../sinking-consul/server/app/service/node/create.go)。
- `IsLock(key) bool` 仅检查当前时刻是否仍在锁定期内。锁使用独立的到期时间表，必须传正时长，0 或负值会立即失效。锁没有续期和持有者校验。操作超过有效期后，旧调用解锁可能误删后来者的锁。
- `cleanupInterval > 0` 时，后台定期清理过期缓存和锁。关闭定期清理后，读取仍会判断是否过期。具体类型 `*Cache` 还提供 `CleanExpiredLock()` 手动清理过期锁。
- `Close()` 可重复调用，会停止并等待清理协程，清空锁表，保留缓存值。请先等待业务结束再关闭。

源码见 [接口](../../../../sinking-consul/server/app/util/cache/cache.go) 和 [内存实现](../../../../sinking-consul/server/app/util/cache/memory.go)。项目使用的时长见 [缓存常量](../../../../sinking-consul/server/app/constant/cache.go) 和 [锁常量](../../../../sinking-consul/server/app/constant/lock.go)。
