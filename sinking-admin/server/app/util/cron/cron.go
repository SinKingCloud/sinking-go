package cron

import (
	"errors"
	"sync"
	"time"

	robfig "github.com/robfig/cron/v3"
)

// Cron 定时任务实例
type Cron struct {
	ins     *robfig.Cron
	mu      sync.RWMutex
	parser  robfig.Parser
	entries map[string]robfig.EntryID
}

// New 实例化定时任务
func New() *Cron {
	return &Cron{
		ins: robfig.New(
			robfig.WithSeconds(),
			robfig.WithChain(robfig.Recover(robfig.DefaultLogger)),
		),
		parser: robfig.NewParser(
			robfig.Second | robfig.Minute | robfig.Hour | robfig.Dom | robfig.Month | robfig.Dow | robfig.Descriptor,
		),
		entries: make(map[string]robfig.EntryID),
	}
}

// Validate 验证表达式
func (s *Cron) Validate(spec string) error {
	if spec == "" {
		return errors.New("任务表达式不能为空")
	}
	if _, err := s.parser.Parse(spec); err != nil {
		return errors.New("任务表达式验证失败")
	}
	return nil
}

// interval 同一任务的 @every 以数据库时间为起点，避免各节点从各自的启动时间计时。
type interval struct {
	start time.Time
	delay time.Duration
}

func (i interval) Next(t time.Time) time.Time {
	if t.Before(i.start) {
		return i.start.Add(i.delay)
	}
	return t.Add(i.delay - t.Sub(i.start)%i.delay)
}

// AddFunc 注册任务，同名时自动替换。回调使用计划触发时间，避免协程调度延迟影响集群去重。
func (s *Cron) AddFunc(name string, spec string, start time.Time, cmd func(time.Time)) error {
	if name == "" || cmd == nil {
		return errors.New("任务名称和执行方法不能为空")
	}
	schedule, err := s.parser.Parse(spec)
	if err != nil {
		return errors.New("任务表达式验证失败")
	}
	if every, ok := schedule.(robfig.ConstantDelaySchedule); ok && !start.IsZero() {
		schedule = interval{start: start.Truncate(time.Second), delay: every.Delay}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.entries[name]; ok {
		s.ins.Remove(id)
	}
	var id robfig.EntryID
	id = s.ins.Schedule(schedule, robfig.FuncJob(func() {
		s.mu.RLock()
		current := s.entries[name]
		s.mu.RUnlock()
		if current != id {
			return
		}
		if t := s.ins.Entry(id).Prev; !t.IsZero() {
			cmd(t)
		}
	}))
	s.entries[name] = id
	return nil
}

// Remove 移除任务
func (s *Cron) Remove(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.entries[name]; ok {
		s.ins.Remove(id)
		delete(s.entries, name)
	}
}

// Start 启动
func (s *Cron) Start() {
	s.ins.Start()
}

// Stop 停止
func (s *Cron) Stop() {
	<-s.ins.Stop().Done()
}
