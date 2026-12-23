package task

import (
	"crypto/rand"
	"fmt"
	"server/app/constant"
	"server/app/enum/task_status"
	"server/app/enum/task_type"
	"server/app/model"
	queueTask "server/app/queue/task"
	"server/app/util/cmd"
	"strings"
)

// Register 注册任务方法，Start 只为 Id 大于 0 的方法补齐默认任务。
func (s *service) Register(script string, method Method) {
	script = strings.TrimSpace(script)
	if script == "" || method.Run == nil {
		panic("任务方法名和执行函数不能为空")
	}
	s.handlerLock.Lock()
	defer s.handlerLock.Unlock()
	s.handlers[script] = method
}

// Run 手动运行一次任务，允许主动执行已暂停的任务
func (s *service) Run(id int64) error {
	info, err := s.FindById(id, true)
	if err != nil {
		return err
	}
	return s.taskQueue.SendUnicastTask(&queueTask.Message{Id: info.Id, RunId: rand.Text()})
}

// loadTask 手动任务可以在暂停时执行，自动任务只接受当前调度表达式。
func (s *service) loadTask(message *queueTask.Message) (*model.Task, error) {
	info, err := s.repositoryTask.FindById(message.Id)
	if err != nil || info == nil {
		return nil, err
	}
	if message.Spec != "" && (info.Status != task_status.Running || info.Spec != message.Spec) {
		return nil, nil
	}
	return info, nil
}

// execute 执行脚本或已注册的本地方法
func (s *service) execute(info *model.Task) {
	defer func() {
		if e := recover(); e != nil {
			s.log(info.Id, "任务执行异常", fmt.Sprint(e))
		}
	}()
	s.log(info.Id, "开始执行任务", info.Name)
	switch info.Type {
	case task_type.Script:
		exec := cmd.NewScriptExec(constant.TempPath, 600, func(line string) {
			if strings.TrimSpace(line) != "" {
				s.log(info.Id, line)
			}
		})
		if _, _, err := exec.Execute(info.Script); err != nil {
			s.log(info.Id, "执行脚本失败", err.Error())
			return
		}
	case task_type.Method:
		s.handlerLock.RLock()
		handler := s.handlers[strings.TrimSpace(info.Script)].Run
		s.handlerLock.RUnlock()
		if handler == nil {
			s.log(info.Id, "任务方法不存在", info.Script)
			return
		}
		if err := handler(); err != nil {
			s.log(info.Id, "执行方法失败", err.Error())
			return
		}
	default:
		s.log(info.Id, "任务类型字段不合法")
		return
	}
	s.log(info.Id, "任务执行成功", info.Name)
}
