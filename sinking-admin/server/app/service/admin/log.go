package admin

import (
	"errors"
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/model"
	queueUserLog "server/app/queue/user_log"
	repositoryAdminLog "server/app/repository/admin_log"
	"server/app/util/ip"
	"server/app/util/page"
	"server/app/util/str"
	"server/global"
	"strings"
	"time"
)

// SelectLog 查询用户操作日志
func (s *service) SelectLog(where *repositoryAdminLog.SelectAdminLog, queryPage *page.Query) (*page.Result[*model.AdminLog], error) {
	if where != nil {
		if where.UserId != nil && *where.UserId <= 0 {
			return nil, errors.New("用户ID格式错误")
		}
		if where.Type != nil {
			if _, ok := user_log_type.Map()[*where.Type]; !ok {
				return nil, errors.New("类型参数不合法")
			}
		}
	}
	return s.repositoryAdminLog.Select(where, queryPage)
}

// CreateLog 异步创建用户操作日志，成功表示消息已入队。
func (s *service) CreateLog(userId int64, requestId string, requestIp string, types int, title string, content string) error {
	id, err := str.GetSnowWorkIns().TryGetId()
	if err != nil {
		return err
	}
	if userId <= 0 {
		return errors.New("用户ID格式错误")
	}
	if _, ok := user_log_type.Map()[types]; !ok {
		return errors.New("类型参数不合法")
	}
	if title == "" {
		return errors.New("日志标题不能为空")
	}
	return s.logQueue.SendUnicastTask(&queueUserLog.Task{
		Log: &model.AdminLog{
			Id:         id,
			UserId:     userId,
			RequestId:  requestId,
			RequestIp:  requestIp,
			Type:       types,
			Title:      title,
			Content:    content,
			CreateTime: str.DateTime(time.Now()),
		},
	})
}

// consumeLogTask 消费用户操作日志消息。
func (s *service) consumeLogTask(task *queueUserLog.Task) error {
	if task == nil || task.Log == nil {
		global.App.Log.Println("用户操作日志消息为空")
		return nil
	}
	data := task.Log
	if _, ok := user_log_type.Map()[data.Type]; !ok || data.Id <= 0 || data.UserId <= 0 || data.Title == "" || time.Time(data.CreateTime).IsZero() {
		global.App.Log.Println("用户操作日志消息参数不合法")
		return nil
	}
	data.Location = "未知"
	ipInfo, err := ip.Query(data.RequestIp)
	if err == nil && ipInfo != nil {
		data.Location = strings.ReplaceAll(fmt.Sprintf("%s %s %s %s", ipInfo.Country, ipInfo.Province, ipInfo.City, ipInfo.Isp), "  ", "")
	}
	unlock, ok := s.lockUser(data.UserId)
	if !ok {
		return errors.New("等待写入操作日志超时")
	}
	defer unlock()
	user, err := s.repositoryAdmin.FindById(data.UserId)
	if err != nil || user == nil {
		return err
	}
	return s.repositoryAdminLog.Create(data)
}
