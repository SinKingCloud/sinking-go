package socket

import (
	"errors"

	"github.com/SinKingCloud/sinking-go/sinking-websocket"
)

// SendToLocalId 给指定group指定id发送消息
func (s *service) SendToLocalId(group string, id string, messageType int, payload []byte) error {
	connections := s.getConnections(group, id)
	switch len(connections) {
	case 0:
		// 转发期间页面可能已经关闭。
		return nil
	case 1:
		return connections[0].Send(messageType, payload)
	}
	// 同一会话多个页面共用已编码的消息，慢连接不会阻塞其他页面。
	message, err := sinking_websocket.PrepareMessage(messageType, payload)
	if err != nil {
		return err
	}
	var pending []*sinking_websocket.Connection
	var sendErr error
	for _, conn := range connections {
		err = conn.TrySendPrepared(message)
		if errors.Is(err, sinking_websocket.ErrSendQueueFull) {
			pending = append(pending, conn)
		} else if err != nil && !errors.Is(err, sinking_websocket.ErrConnectionClosed) {
			sendErr = errors.Join(sendErr, err)
		}
	}
	// 优先投递可写的连接，再等待积压的页面，保持定向消息原有的排队行为。
	for _, conn := range pending {
		if err = conn.SendPrepared(message); err != nil && !errors.Is(err, sinking_websocket.ErrConnectionClosed) {
			sendErr = errors.Join(sendErr, err)
		}
	}
	return sendErr
}

// SendToLocalAll 给指定group所有id发送消息
func (s *service) SendToLocalAll(group string, messageType int, payload []byte) (queued int, dropped int, closed int, err error) {
	pool := s.getConnectionPool(group)
	if pool == nil {
		return 0, 0, 0, nil
	}
	result, err := pool.registry.Broadcast(messageType, payload)
	if err != nil {
		return 0, 0, 0, err
	}
	return result.Queued, result.Dropped, result.Closed, nil
}
