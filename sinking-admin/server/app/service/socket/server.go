package socket

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"hash/maphash"
	"net/http"
	"server/app/constant"
	"server/app/util/str"
	"server/global"
	"strings"
	"time"

	"github.com/SinKingCloud/sinking-go/sinking-websocket"
)

type sessionKey struct{}

type session struct {
	group   string
	id      string
	renewAt time.Time
}

// Server 在升级连接前校验一次性凭证。
func (s *service) Server(token string) (http.Handler, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, errors.New("服务已关闭")
	}
	if s.getServer == nil {
		return nil, errors.New("消息推送服务未初始化")
	}
	group, id, err := s.getConnectionTokenInfo(token)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		if s.closed {
			s.mu.RUnlock()
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		s.connections.Add(1)
		s.mu.RUnlock()
		defer s.connections.Done()

		ctx := context.WithValue(r.Context(), sessionKey{}, &session{group: group, id: id})
		resp := make(http.Header)
		resp.Set("Sec-WebSocket-Protocol", token)
		_ = s.getServer().Handle(w, r.WithContext(ctx), resp)
	}), nil
}

// Close HTTP 停止接入后，通知所有页面断开，等待连接回调结束。
func (s *service) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		s.connections.Wait()
		return
	}
	s.closed = true
	s.mu.Unlock()

	// 先发送 1001 关闭帧，让已排队的消息正常写完。
	payload := binary.BigEndian.AppendUint16(nil, 1001)
	var registries []*sinking_websocket.Registry
	for i := range s.groupShards {
		s.groupShards[i].Range(func(_, value any) bool {
			registry := value.(*connectionPool).registry
			_, _ = registry.Broadcast(sinking_websocket.CloseMessage, payload)
			registries = append(registries, registry)
			return true
		})
	}
	done := make(chan struct{})
	go func() {
		s.connections.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		for _, registry := range registries {
			registry.Close()
		}
		<-done
	}
}

// newServer 创建本机 WebSocket 服务
func (s *service) newServer() *sinking_websocket.Server {
	return sinking_websocket.NewServer(
		sinking_websocket.WithConnectionIDResolver(func(*http.Request) (string, error) {
			return rand.Text(), nil
		}),
		sinking_websocket.WithConnectHandler(func(connection *sinking_websocket.Connection) error {
			// 握手期间可能已经开始关闭，不能在遍历连接池后再登记。
			s.mu.RLock()
			defer s.mu.RUnlock()
			if s.closed {
				return errors.New("服务已关闭")
			}
			info := connection.Request().Context().Value(sessionKey{}).(*session)
			s.setConnection(info.group, info.id, connection)
			return s.setConnectionId(info, connection.ID())
		}),
		sinking_websocket.WithPongHandler(func(connection *sinking_websocket.Connection, payload string) {
			info := connection.Request().Context().Value(sessionKey{}).(*session)
			s.renewConnectionId(info, connection.ID())
		}),
		sinking_websocket.WithDisconnectHandler(func(connection *sinking_websocket.Connection, err error) {
			info := connection.Request().Context().Value(sessionKey{}).(*session)
			s.deleteConnection(info.group, info.id, connection)
			if err := s.queue.Unbind(info.group, info.id, connection.ID()); err != nil {
				global.App.Log.Println("移除连接路由失败", err)
			}
		}),
	)
}

// GenConnectionToken 生成授权连接token
func (s *service) GenConnectionToken(group string, id string) (string, error) {
	token := str.NewStringTool(str.GetSnowWorkIns().GetUuid()).Md5(true)
	primary := group + "|" + id
	if !s.cache.SetWithExpire(constant.CacheNameWithSocketToken+token, primary, constant.CacheTimeWithSocketToken) {
		return "", errors.New("获取连接token失败")
	}
	return token, nil
}

// getConnectionTokenInfo 获取token信息
func (s *service) getConnectionTokenInfo(token string) (group string, id string, err error) {
	key := constant.CacheNameWithSocketToken + token
	lockKey := constant.LockSocketToken + token
	if !s.cache.Lock(lockKey, constant.LockTimeSocketToken) {
		return "", "", errors.New("该token未授权")
	}
	defer s.cache.UnLock(lockKey)
	value, exists := s.cache.Get(key)
	if !exists || value == "" {
		return "", "", errors.New("该token未授权")
	}
	group, id, ok := strings.Cut(value, "|")
	if !ok || group == "" || id == "" {
		return "", "", errors.New("该token无效")
	}
	if !s.cache.Delete(key) {
		return "", "", errors.New("该token未授权")
	}
	return group, id, nil
}

// setConnectionId 登记本机连接，按连接分散首次续期时间。
func (s *service) setConnectionId(info *session, connectionId string) error {
	if err := s.queue.Bind(info.group, info.id, connectionId); err != nil {
		return err
	}
	offset := maphash.String(s.groupSeed, connectionId) % uint64(constant.CacheTimeWithSocketRenew)
	info.renewAt = time.Now().Add(time.Duration(offset))
	return nil
}

// renewConnectionId 只续期实际收到心跳的连接，写入失败时在下次心跳重试。
func (s *service) renewConnectionId(info *session, connectionId string) {
	now := time.Now()
	if now.Before(info.renewAt) {
		return
	}
	if err := s.queue.Bind(info.group, info.id, connectionId); err != nil {
		global.App.Log.Println("续期连接路由失败", err)
		return
	}
	info.renewAt = now.Add(constant.CacheTimeWithSocketRenew)
}
