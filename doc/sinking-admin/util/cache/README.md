# cache 业务缓存接口

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/cache)

使用 `server/app/util/cache` 中的 `cache.Interface` 读写字符串、计数或获取分布式锁。[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 把同一个 [Redis 客户端](../redis/README.md) 注入 `global.App.Cache` 和 `global.App.Redis`。[服务装配](../../../../sinking-admin/server/app/service/service.go)将 `global.App.Cache` 作为 `cache.Interface` 传给业务服务。

## 缓存接口

键名没有自动前缀，项目已有的键和有效期见 [缓存常量](../../../../sinking-admin/server/app/constant/cache.go)。`ttl int64` 的单位是**毫秒**。例如 30 秒写作 `(30 * time.Second).Milliseconds()`，直接转为 `int64` 得到的是纳秒数。

| 方法 | Redis 实现的行为 |
| --- | --- |
| `Get(key) (string, bool)` | 只命中非空字符串。键不存在、值为空串或读取失败均返回 `"", false`。 |
| `Set(key, value) bool` | 覆盖字符串并清除原有效期。 |
| `SetWithExpire(key, value, ttl) bool` | 覆盖字符串并设置有效期，0 表示不过期。 |
| `SetExpire(key, ttl) bool` | 修改已有键的有效期。非正期限会删除该键，键缺失或命令失败返回 false。 |
| `Remember(key, fun, ttl) string` | 未命中时调用 `fun func() string`，尝试写回后返回结果。写入失败不影响返回值。 |
| `Delete(keys ...string) bool` | 每批最多删除 500 个键。无参数或键不存在也可以返回 true。 |
| `Inc(key) int` / `Dec(key) int` | 返回加减后的整数，缺失时从 0 开始。错误也返回 0，新键不自动过期。 |
| `Lock(key string, ttl int64) bool` | 用 `SetNX` 写入值 `1` 并设置固定有效期。键已存在或命令失败时返回 false。 |
| `IsLock(key string) bool` | 键值能解析为整数 `1` 时返回 true。 |
| `UnLock(keys ...string) bool` | 调用 `Delete` 删除指定的锁，不核对持有者。 |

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

- [滑块答案](../../../../sinking-admin/server/app/service/verify/captcha.go)和 [WebSocket 连接凭证](../../../../sinking-admin/server/app/service/socket/server.go)用 `SetWithExpire` 保存。校验时先用 `Lock` 锁定对应凭证，再调用 `Get` 和 `Delete`，返回时用 `UnLock` 释放锁。滑块用 `constant.LockVerify + cacheKey` 和 `constant.LockTimeVerify`，锁有效期为 10 秒。WebSocket 用 `constant.LockSocketToken + token` 和 `constant.LockTimeSocketToken`，锁有效期为 30 秒。完整示例见[滑块校验](../captcha/README.md)。
- [任务调度](../../../../sinking-admin/server/app/service/task/lifecycle.go)按任务 ID、触发时刻和表达式加 60 秒的锁，投递失败时提前释放。[任务消费者](../../../../sinking-admin/server/app/service/task/queue.go)执行前按执行编号加锁，同一编号在一小时内最多执行一次。这两类去重标记由 Redis 到期清除。
- 短时互斥使用独立的[锁键](../../../../sinking-admin/server/app/constant/lock.go)。锁的有效期应覆盖完整操作，获取成功后用 `defer c.UnLock(key)` 释放。超时后其他节点可能已获得同名锁，此时解锁会删除新锁。见[单锁示例](../redis/README.md#示例)和[批量释放](../redis/README.md#批量释放)。

接口定义见 [cache.go](../../../../sinking-admin/server/app/util/cache/cache.go)。共享连接由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 统一关闭。
