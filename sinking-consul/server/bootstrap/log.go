package bootstrap

import (
	"log"

	"server/global"
)

// LoadLog 未指定日志实例时使用默认日志。
func LoadLog() {
	if global.App.Log == nil {
		global.App.SetLog(log.Default())
	}
}
