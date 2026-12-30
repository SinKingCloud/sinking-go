package bootstrap

import (
	"log"

	"server/global"
)

// LoadLog 让使用标准库日志的 Web 框架和 GORM 与应用共用日志输出。
func LoadLog() {
	if global.App.Log == nil {
		global.App.SetLog(log.Default())
	} else if global.App.Log != log.Default() {
		log.SetOutput(global.App.Log.Writer())
		log.SetFlags(global.App.Log.Flags())
		log.SetPrefix(global.App.Log.Prefix())
	}
}
