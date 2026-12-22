package bootstrap

import "server/global"

func Load() {
	LoadConf()
	LoadLog()
	LoadCache()
	LoadDatabase()
}

// Close 释放已加载的全局资源
func Close() error {
	if global.App.Cache != nil {
		global.App.Cache.Close()
		global.App.Cache = nil
	}
	if global.App.Database != nil {
		err := global.App.Database.Close()
		global.App.Database = nil
		return err
	}
	return nil
}
