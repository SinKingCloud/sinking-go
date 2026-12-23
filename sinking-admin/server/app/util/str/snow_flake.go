package str

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	idBatchSize = 128
	maxSafeId   = 1<<53 - 1 // 前端 JavaScript 可精确表示的最大整数
)

var instance = &Worker{key: "sinking-admin:snowflake"}

// Redis 时间提供高 42 位毫秒时间戳，低 11 位为序号。
// 所有节点共用同一个最大已分配值，时钟回拨或同毫秒序号用尽时继续递增。
// 使用十进制字符串保存完整整数，避免 Lua 自动转换时丢失精度。
var reserveIds = redis.NewScript(`
	redis.replicate_commands()
	local last = tonumber(redis.call("GET", KEYS[1]) or "0")
	if not last or last < tonumber(ARGV[1]) then
		return redis.error_reply("invalid snowflake sequence")
	end
	local now = redis.call("TIME")
	local millis = now[1] * 1000 + math.floor(now[2] / 1000)
	local first = math.max(millis * 2048, last + 1)
	local high = first + tonumber(ARGV[2]) - 1
	if high > tonumber(ARGV[3]) then
		return redis.error_reply("snowflake sequence exhausted")
	end
	redis.call("SET", KEYS[1], string.format("%.0f", high))
	return high
`)

// Worker 节点仅使用 Redis 已分配的号段。
type Worker struct {
	mu     sync.Mutex
	client redis.UniversalClient
	key    string
	next   int64
	high   int64
	at     time.Time
	err    error
}

// InitSnowWorker 初始化并校验共享 ID 序列。
func InitSnowWorker(client redis.UniversalClient) error {
	instance.mu.Lock()
	defer instance.mu.Unlock()
	instance.client = client
	instance.high = 0
	instance.next = 0
	return instance.reserve()
}

// GetSnowWorkIns 获取静态对象
func GetSnowWorkIns() *Worker {
	return instance
}

func (w *Worker) reserve() error {
	if w.client == nil {
		return errors.New("ID生成器尚未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	high, err := reserveIds.Run(ctx, w.client, []string{w.key}, w.high, idBatchSize, maxSafeId).Int64()
	w.at = time.Now()
	if err != nil {
		w.err = fmt.Errorf("分配ID号段失败: %w", err)
		return w.err
	}
	w.err = nil
	w.next = high - idBatchSize + 1
	w.high = high
	return nil
}

// GetId 获取唯一 ID，Redis 异常时禁止本地补号。
func (w *Worker) GetId() int64 {
	id, err := w.TryGetId()
	if err != nil {
		panic(err)
	}
	return id
}

// TryGetId 返回唯一 ID 或分配错误。弃用过时号段以保持时间排序。
func (w *Worker) TryGetId() (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil && time.Since(w.at) < time.Second {
		return 0, w.err
	}
	if w.next == 0 || w.next > w.high || time.Since(w.at) >= time.Millisecond {
		if err := w.reserve(); err != nil {
			return 0, err
		}
	}
	id := w.next
	w.next++
	return id, nil
}

// GetUuid 直接生成随机标识，保持原有的 6-4-4-6-12 格式。
func (*Worker) GetUuid() string {
	var data [16]byte
	_, _ = rand.Read(data[:])
	return fmt.Sprintf("%x-%x-%x-%x-%x", data[:3], data[3:5], data[5:7], data[7:10], data[10:])
}
