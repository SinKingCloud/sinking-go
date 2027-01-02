package socket

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"runtime"
	"strings"

	"server/app/util/queue"
	"server/global"

	"github.com/SinKingCloud/sinking-go/sinking-websocket"
)

const TopicName = "socket"

// Message 消息类型
type Message struct {
	Group  string
	Id     string
	IsText bool
	Data   []byte
}

// Queue 消息队列
type Queue struct {
	client        queue.Queue
	node          string
	handler       *Handler
	searchUnicast *queue.UnicastClient[*Message]
	sendUnicast   *queue.BroadcastClient[*Message]
	sendBroadcast *queue.BroadcastClient[*Message]
}

type Handler struct {
	SendToLocalId  func(group string, id string, messageType int, payload []byte) error
	SendToLocalAll func(group string, messageType int, payload []byte) (queued int, dropped int, closed int, err error)
}

// Name 消息队列名称
func (s *Queue) Name(isAll bool, name ...string) string {
	str := strings.Builder{}
	str.WriteString(TopicName)
	if isAll {
		str.WriteString("-all")
	} else {
		str.WriteString("-one")
	}
	if len(name) > 0 {
		str.WriteString("-")
		str.WriteString(strings.ReplaceAll(strings.ReplaceAll(name[0], ":", "_"), ".", "_"))
	} else if !isAll {
		str.WriteString("-")
		str.WriteString(s.node)
	}
	return str.String()
}

// SetHandler 设置socket队列业务处理器。
func (s *Queue) SetHandler(handler *Handler) {
	s.handler = handler
	if s.searchUnicast != nil {
		s.searchUnicast.SetConsumer(s.consumeSearchMessage)
	}
	if s.sendUnicast != nil {
		s.sendUnicast.SetConsumer(s.consumeLocalIdMessage)
	}
	if s.sendBroadcast != nil {
		s.sendBroadcast.SetConsumer(s.consumeLocalAllMessage)
	}
}

// listen 先订阅路由查询，再订阅当前节点的单播和广播。
func (s *Queue) listen() error {
	producers := runtime.NumCPU()
	consumers := producers * 2

	// Stop 会关闭客户端的所有订阅，三个订阅各自管理生命周期。
	client, err := queue.New()
	if err != nil {
		return err
	}
	s.searchUnicast, err = queue.RegisterUnicast[*Message](client, TopicName+"-send", producers, consumers, nil)
	if err != nil {
		return err
	}

	client, err = queue.New()
	if err != nil {
		return err
	}
	s.sendUnicast, err = queue.RegisterBroadcast[*Message](client, s.Name(false), producers, consumers, nil)
	if err != nil {
		return err
	}

	client, err = queue.New()
	if err != nil {
		return err
	}
	s.sendBroadcast, err = queue.RegisterBroadcast[*Message](client, s.Name(true), producers, consumers, nil)
	return err
}

// Close 先等地址查找和转发完成，再停止本机单播、广播。
func (s *Queue) Close() {
	if s.searchUnicast != nil {
		_ = s.searchUnicast.Stop()
	}
	if s.sendUnicast != nil {
		_ = s.sendUnicast.Stop()
	}
	if s.sendBroadcast != nil {
		_ = s.sendBroadcast.Stop()
	}
	if s.client != nil {
		s.client.Close()
	}
}

// consumeSearchMessage 每个在线节点只转发一次，节点内再按会话分发。
func (s *Queue) consumeSearchMessage(message *Message) error {
	if message == nil {
		return errors.New("获取消息失败")
	}
	nodes, err := s.getNodes(message.Group, message.Id)
	if err != nil || len(nodes) == 0 {
		return err
	}
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	body := string(data)
	var sendErr error
	for node := range nodes {
		if _, err = s.client.SendBroadcast(s.Name(false, node), body); err != nil {
			sendErr = errors.Join(sendErr, err)
		}
	}
	return sendErr
}

// consumeLocalIdMessage 消费本机单播消息。
func (s *Queue) consumeLocalIdMessage(message *Message) error {
	if message == nil {
		return errors.New("获取消息失败")
	}
	messageType := sinking_websocket.BinaryMessage
	if message.IsText {
		messageType = sinking_websocket.TextMessage
	}
	if s.handler == nil || s.handler.SendToLocalId == nil {
		return errors.New("单播处理器未初始化")
	}
	return s.handler.SendToLocalId(message.Group, message.Id, messageType, message.Data)
}

// consumeLocalAllMessage 消费本机广播消息。
func (s *Queue) consumeLocalAllMessage(message *Message) error {
	if message == nil {
		return errors.New("获取消息失败")
	}
	messageType := sinking_websocket.BinaryMessage
	if message.IsText {
		messageType = sinking_websocket.TextMessage
	}
	if s.handler == nil || s.handler.SendToLocalAll == nil {
		return errors.New("广播处理器未初始化")
	}
	_, _, _, err := s.handler.SendToLocalAll(message.Group, messageType, message.Data)
	return err
}

// Register 注册消息队列
func Register() (*Queue, error) {
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	ins := &Queue{client: client, node: rand.Text()}
	if err := ins.listen(); err != nil {
		ins.Close()
		return nil, errors.Join(errors.New("初始化推送队列失败"), err)
	}
	global.App.Log.Println(ins.Name(false) + " queue初始化成功")
	global.App.Log.Println(ins.Name(true) + " queue初始化成功")
	return ins, nil
}
