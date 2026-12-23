package task_type

const (
	Script = iota //脚本
	Method        //调用方法
)

// Map 数据
func Map() map[int]string {
	return map[int]string{
		Script: "系统脚本",
		Method: "调用方法",
	}
}
