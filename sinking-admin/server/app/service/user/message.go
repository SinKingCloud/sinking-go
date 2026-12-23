package user

import (
	"errors"
	"server/app/enum/message_status"
	"server/app/model"
	queueMessage "server/app/queue/message"
	repositoryUserMessage "server/app/repository/user_message"
	"server/app/util/page"
	"server/app/util/str"
	"strings"
	"time"
)

// CreateMessage 创建用户消息
func (s *service) CreateMessage(userId int64, title string, content string) error {
	if userId <= 0 {
		return errors.New("用户信息错误")
	}
	return s.CreateMessages([]int64{userId}, title, content)
}

// CreateMessages 批量创建用户消息
func (s *service) CreateMessages(userIds []int64, title string, content string) error {
	if len(userIds) == 0 {
		return errors.New("用户列表不能为空")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("消息标题不能为空")
	}
	ids := s.uniqueIds(userIds)
	if len(ids) == 0 {
		return errors.New("用户列表不能为空")
	}
	if s.messageQueue == nil {
		return errors.New("消息队列未初始化")
	}
	const createQueueBatchSize = 1000
	for start := 0; start < len(ids); start += createQueueBatchSize {
		end := start + createQueueBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		messageIds := make([]int64, end-start)
		for i := range messageIds {
			id, err := str.GetSnowWorkIns().TryGetId()
			if err != nil {
				return err
			}
			messageIds[i] = id
		}
		if err := s.messageQueue.SendUnicastTask(&queueMessage.Task{
			Ids:     messageIds,
			UserIds: ids[start:end],
			Title:   title,
			Content: content,
		}); err != nil {
			return err
		}
	}
	return nil
}

// consumeMessage 消费创建消息任务。
func (s *service) consumeMessage(task *queueMessage.Task) error {
	if task == nil {
		return errors.New("消息任务不能为空")
	}
	if len(task.UserIds) == 0 {
		return errors.New("用户列表不能为空")
	}
	title := strings.TrimSpace(task.Title)
	if title == "" {
		return errors.New("消息标题不能为空")
	}
	if len(task.Ids) != len(task.UserIds) {
		return errors.New("消息编号无效")
	}
	messages := make([]*model.UserMessage, 0, len(task.Ids))
	for i, userId := range task.UserIds {
		if userId <= 0 || task.Ids[i] <= 0 {
			return errors.New("消息编号无效")
		}
		messages = append(messages, &model.UserMessage{
			Id:      task.Ids[i],
			UserId:  userId,
			Title:   title,
			Content: task.Content,
			Status:  message_status.Unread,
		})
	}
	if err := s.repositoryUserMessage.Creates(messages); err != nil {
		return err
	}
	s.notifyMessageRefresh(task.UserIds)
	return nil
}

// ReadMessage 设置用户消息为已读
func (s *service) ReadMessage(userId int64, ids []int64) error {
	if userId <= 0 {
		return errors.New("用户信息错误")
	}
	ids = s.uniqueIds(ids)
	if len(ids) == 0 {
		return errors.New("消息列表不能为空")
	}
	return s.markMessagesRead(userId, ids)
}

// ReadAllMessages 设置用户全部消息为已读
func (s *service) ReadAllMessages(userId int64) error {
	if userId <= 0 {
		return errors.New("用户信息错误")
	}
	return s.markMessagesRead(userId, nil)
}

// markMessagesRead 仅全部已读时传入空列表
func (s *service) markMessagesRead(userId int64, ids []int64) error {
	readTime := str.DateTime(time.Now())
	status := message_status.Read
	if err := s.repositoryUserMessage.UpdateByIdsAndUserId(ids, userId, &repositoryUserMessage.UpdateMessage{
		Status:   &status,
		ReadTime: &readTime,
	}); err != nil {
		return err
	}
	s.notifyMessageRefresh([]int64{userId})
	return nil
}

// DeleteMessages 删除用户消息
func (s *service) DeleteMessages(userId int64, ids []int64) error {
	if userId <= 0 {
		return errors.New("用户信息错误")
	}
	ids = s.uniqueIds(ids)
	if len(ids) == 0 {
		return errors.New("消息列表不能为空")
	}
	if err := s.repositoryUserMessage.DeleteByIdsAndUserId(ids, userId); err != nil {
		return err
	}
	s.notifyMessageRefresh([]int64{userId})
	return nil
}

// ClearMessages 清空用户消息
func (s *service) ClearMessages(userId int64) error {
	if userId <= 0 {
		return errors.New("用户信息错误")
	}
	if err := s.repositoryUserMessage.DeleteByUserId(userId); err != nil {
		return err
	}
	s.notifyMessageRefresh([]int64{userId})
	return nil
}

// SelectMessages 查询用户消息列表
func (s *service) SelectMessages(userId int64, where *repositoryUserMessage.SelectMessage, queryPage *page.Query) (*page.Result[*repositoryUserMessage.Message], error) {
	if userId <= 0 {
		return nil, errors.New("用户信息错误")
	}
	if where == nil {
		where = &repositoryUserMessage.SelectMessage{}
	}
	where.UserId = &userId
	if where.Status != nil {
		if _, ok := message_status.Map()[*where.Status]; !ok {
			return nil, errors.New("消息状态参数不合法")
		}
	}
	return s.repositoryUserMessage.Select(where, queryPage)
}

// GetMessageInfo 查询用户消息详情，未读消息会自动标记为已读。
func (s *service) GetMessageInfo(userId int64, id int64) (*Message, error) {
	if userId <= 0 || id <= 0 {
		return nil, errors.New("参数错误")
	}
	info, err := s.repositoryUserMessage.FindByIdAndUserId(id, userId)
	if err != nil {
		return nil, err
	}
	if info == nil || info.Id <= 0 {
		return nil, errors.New("消息不存在")
	}
	if info.Status == message_status.Unread {
		readTime := str.DateTime(time.Now())
		status := message_status.Read
		err = s.repositoryUserMessage.UpdateByIdAndUserId(info.Id, userId, &repositoryUserMessage.UpdateMessage{
			Status:   &status,
			ReadTime: &readTime,
		})
		if err != nil {
			return nil, err
		}
		info.Status = message_status.Read
		info.ReadTime = readTime
		info.UpdateTime = readTime
		s.notifyMessageRefresh([]int64{userId})
	}
	return &Message{
		Id:         info.Id,
		Title:      info.Title,
		Content:    info.Content,
		Status:     info.Status,
		ReadTime:   info.ReadTime,
		CreateTime: info.CreateTime,
		UpdateTime: info.UpdateTime,
	}, nil
}

// notifyMessageRefresh 通知前台刷新消息列表。
func (s *service) notifyMessageRefresh(userIds []int64) {
	if s.socketService != nil {
		s.socketService.NotifyMessageRefresh(userIds)
	}
}

// uniqueIds 按传入顺序保留有效且不重复的编号
func (s *service) uniqueIds(ids []int64) []int64 {
	result := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
