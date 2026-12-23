package socket

import (
	"encoding/json"
	"errors"
	"log"
	"server/app/constant"
	"server/app/util/str"
	"strconv"
	"time"
)

// NotifyMessageRefresh 提醒前台重新拉取消息，推送失败不影响已入库的站内信
func (s *service) NotifyMessageRefresh(userIds []int64) {
	if len(userIds) == 0 {
		return
	}
	id, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		log.Println("生成消息提醒编号失败", err)
		return
	}
	err = s.SendMessage(&Message{
		Id:   strconv.FormatInt(id, 10),
		Type: MessageRefresh,
		Data: map[string]bool{"refresh": true},
		Time: time.Now().UnixMilli(),
	}, userIds)
	if err != nil {
		log.Println("发送消息提醒失败", err)
	}
}

// SendMessage 向指定前台用户或会话发送消息，不指定接收人时广播。
func (s *service) SendMessage(message *Message, to ...interface{}) error {
	if message == nil {
		return errors.New("消息不能为空")
	}
	if s.queue == nil {
		return errors.New("消息推送服务未初始化")
	}
	data, err := json.Marshal(message)
	if err != nil {
		return errors.New("处理消息失败")
	}
	if len(to) == 0 {
		return s.queue.SendToAll(constant.ServiceUser, true, data)
	}
	sessions, err := s.parseSessions(to...)
	if err != nil {
		return err
	}
	for token := range sessions {
		if sendErr := s.queue.SendToId(constant.ServiceUser, token, true, data); sendErr != nil {
			err = sendErr
		}
	}
	return err
}

// parseSessions 合并指定会话与用户的有效会话，同一会话只投递一次。
func (s *service) parseSessions(to ...interface{}) (map[string]struct{}, error) {
	var ids []int64
	sessions := make(map[string]struct{})
	var parse func(items []interface{}) error
	parse = func(items []interface{}) error {
		for _, item := range items {
			switch v := item.(type) {
			case nil:
				continue
			case int:
				ids = append(ids, int64(v))
			case []int:
				for _, id := range v {
					ids = append(ids, int64(id))
				}
			case int64:
				ids = append(ids, v)
			case []int64:
				ids = append(ids, v...)
			case string:
				sessions[v] = struct{}{}
			case []string:
				for _, token := range v {
					sessions[token] = struct{}{}
				}
			case []interface{}:
				if err := parse(v); err != nil {
					return err
				}
			default:
				return errors.New("接收对象类型不支持")
			}
		}
		return nil
	}
	if err := parse(to); err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		tokens, err := s.repositoryUserSession.SelectUnExpireTokensByUserIds(ids)
		if err != nil {
			return nil, errors.New("获取用户会话失败")
		}
		for _, token := range tokens {
			sessions[token] = struct{}{}
		}
	}
	delete(sessions, "")
	return sessions, nil
}
