package task

// Method 内置任务的初始调度和执行方法。
type Method struct {
	Id   int64
	Name string
	Spec string
	Run  func() error
}
