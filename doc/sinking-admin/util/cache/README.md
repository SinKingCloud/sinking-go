# cache 业务缓存接口

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/cache)

使用 `server/app/util/cache` 中的 `cache.Interface` 读写字符串、计数或获取分布式锁。[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 把同一个 [Redis 客户端](../redis/README.md) 注入 `global.App.Cache` 和 `global.App.Redis`。服务通常接收前者，见 [服务装配](../../../../sinking-admin/server/app/service/service.go)。需要传入请求上下文或区分未命中与连接错误时，使用后者的 `GetClient()`。

## 读写与过期

键名没有自动前缀，项目已有的键和有效期见 [缓存常量](../../../../sinking-admin/server/app/constant/cache.go)。`ttl int64` 的单位是**毫秒**。例如 30 秒写作 `(30 * time.Second).Milliseconds()`，直接转为 `int64` 得到的是纳秒数。

| 方法 | Redis 实现的行为 |
| --- | --- |
| `Get(key) (string, bool)` | 只命中非空字符串。键不存在、值为空串或读取失败均返回 `"", false`。 |
| `Take(key) (string, bool)` | 用 `GETDEL` 一次读取并删除字符串，命中规则同 `Get`。空字符串也会被删除。 |
| `Set(key, value) bool` | 覆盖字符串并清除原有效期。 |
| `SetWithExpire(key, value, ttl) bool` | 覆盖字符串并设置有效期，0 表示不过期。 |
| `SetNxWithExpire(key, value, ttl) bool` | 仅在键不存在时写入。期限非正、键已存在或命令失败都返回 false。 |
| `SetExpire(key, ttl) bool` | 修改已有键的有效期。非正期限会删除该键，键缺失或命令失败返回 false。 |
| `Remember(key, fun, ttl) string` | 未命中时调用 `fun func() string`，尝试写回后返回结果。写入失败不影响返回值。 |
| `Delete(keys ...string) bool` | 批量删除。无参数或键不存在也可以返回 true。 |
| `Inc(key) int` / `Dec(key) int` | 返回加减后的整数，缺失时从 0 开始。错误也返回 0，新键不自动过期。 |

## 示例

下面的函数只缓存成功查到的任务名称，调用方式参考 [任务详情查询](../../../../sinking-admin/server/app/service/task/find.go)。如果查询可能失败，用 `Get` 和 `SetWithExpire` 分开处理，保留查询错误。

```go
package example

import (
	"log"
	"strconv"
	"time"

	"server/app/util/cache"
)

func TaskName(c cache.Interface, id int64, load func(int64) (string, error)) (string, error) {
	key := "demo:task:name:" + strconv.FormatInt(id, 10)
	if name, ok := c.Get(key); ok {
		return name, nil
	}
	name, err := load(id)
	if err != nil || name == "" {
		return name, err
	}
	if !c.SetWithExpire(key, name, (30 * time.Second).Milliseconds()) {
		log.Print("任务名称缓存写入失败")
	}
	return name, nil
}
```

对于始终能返回有效字符串的查询，可用 `Remember` 简化代码。它不会合并并发加载，回调返回空串时下次仍会重新加载。修改数据后，等数据库事务提交成功再删除对应缓存。

## 一次性读取、去重与互斥

- [验证码校验](../../../../sinking-admin/server/app/service/verify/captcha.go) 用 `Take` 取走一次性数据。即使后续校验失败，原值也已删除。
- 在固定时间内只允许一次写入时用 `SetNxWithExpire`，参考 [计划任务执行标记](../../../../sinking-admin/server/app/service/task/queue.go)。`Inc` 再 `SetExpire` 会执行两条命令，有可能只完成第一条。
- `unlock, ok := c.Lock(key, ttl)` 需要正期限。获取失败返回 `nil, false`，可能是锁被占用或 Redis 出错。成功后立即安排 `defer unlock()`。释放函数会停止自动续期并校验锁的持有者，见 [锁实现及示例](../redis/README.md)。
- 锁与缓存共用键空间，建议使用独立的[锁键](../../../../sinking-admin/server/app/constant/lock.go)。`IsLock(key) bool` 只检查键是否存在，不能判断持有者。直接以 `Lock` 的结果为准，不要用 `Delete` 释放锁。

接口定义见 [cache.go](../../../../sinking-admin/server/app/util/cache/cache.go)。共享连接由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 统一关闭。
