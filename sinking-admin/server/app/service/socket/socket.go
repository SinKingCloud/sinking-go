package socket

import (
	"hash/maphash"
	"net/http"
	"runtime"
	queueSocket "server/app/queue/socket"
	repositoryUserSession "server/app/repository/user_session"
	"server/app/util/cache"
	"sync"

	"github.com/SinKingCloud/sinking-go/sinking-websocket"
)

// Service service接口
type Service interface {
	Close()                                                     // 关闭本机连接并等待路由清理
	Server(token string) (http.Handler, error)                  // 验证凭证并创建连接处理器
	GenConnectionToken(group string, id string) (string, error) // 生成连接凭证
	SendMessage(message *Message, to ...interface{}) error      // 给前台用户发送消息
	NotifyMessageRefresh(userIds []int64)                       // 通知前台刷新消息
}

// service 注入结构
type service struct {
	repositoryUserSession repositoryUserSession.Interface
	cache                 cache.Interface
	queue                 *queueSocket.Queue
	getServer             func() *sinking_websocket.Server
	mu                    sync.RWMutex
	closed                bool
	connections           sync.WaitGroup
	groupSeed             maphash.Seed
	groupShards           []sync.Map
}

// NewService 实例化service
func NewService(repositoryUserSession repositoryUserSession.Interface, cache cache.Interface, queue *queueSocket.Queue) *service {
	target := runtime.GOMAXPROCS(0) * 4
	shardCount := 1
	for shardCount < target {
		shardCount <<= 1
	}
	ins := &service{
		repositoryUserSession: repositoryUserSession,
		cache:                 cache,
		queue:                 queue,
		groupSeed:             maphash.MakeSeed(),
		groupShards:           make([]sync.Map, shardCount),
	}
	if queue != nil {
		// 首次使用时才创建写入和心跳协程，所有连接共享同一实例。
		ins.getServer = sync.OnceValue(ins.newServer)
		queue.SetHandler(&queueSocket.Handler{
			SendToLocalId:  ins.SendToLocalId,
			SendToLocalAll: ins.SendToLocalAll,
		})
	}
	return ins
}
