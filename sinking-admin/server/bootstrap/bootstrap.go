package bootstrap

import (
	"errors"

	"server/global"
)

// Load 加载配置、缓存和数据库
func Load() error {
	LoadLog()
	if err := LoadConf(); err != nil {
		return err
	}
	if err := LoadCache(); err != nil {
		return err
	}
	return LoadDatabase()
}

// Close 按加载的逆序释放连接，Cache 和 Redis 共用同一个客户端。
func Close() error {
	var err error
	if global.App.Database != nil {
		err = global.App.Database.Close()
		global.App.Database = nil
	}
	if global.App.Redis != nil {
		err = errors.Join(err, global.App.Redis.Close())
		global.App.Redis = nil
		global.App.Cache = nil
	}
	return err
}
