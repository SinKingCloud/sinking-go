package bootstrap

import (
	"server/app/util/captcha"
	"server/global"
)

// Load 加载配置、缓存和数据库
func Load() error {
	LoadLog()
	if err := LoadConf(); err != nil {
		return err
	}
	if err := captcha.InitSlide(); err != nil {
		return err
	}
	LoadCache()
	return LoadDatabase()
}

// Close 按加载的逆序释放数据库和内存缓存
func Close() error {
	var err error
	if global.App.Database != nil {
		err = global.App.Database.Close()
		global.App.Database = nil
	}
	if global.App.Cache != nil {
		global.App.Cache.Close()
		global.App.Cache = nil
	}
	return err
}
