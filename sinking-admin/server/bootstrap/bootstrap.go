package bootstrap

import (
	"errors"
	"strings"

	"server/app/constant"
	"server/app/queue"
	"server/app/service"
	"server/global"

	"github.com/go-sql-driver/mysql"
)

// Load MySQL 主库和 Redis 地址都已配置时才连接业务服务。
func Load() (installed bool, err error) {
	LoadLog()
	if err := mysql.SetLogger(global.App.Log); err != nil {
		return false, err
	}
	if err := LoadConf(); err != nil {
		return false, err
	}
	if strings.TrimSpace(global.App.GetConfig(constant.MysqlMaster)) == "" ||
		strings.TrimSpace(global.App.GetConfig(constant.RedisHost)) == "" {
		return false, nil
	}
	if err := LoadCache(); err != nil {
		return true, err
	}
	return true, LoadDatabase()
}

// Start 正常启动和首次安装共用同一套启动顺序。
func Start(stop <-chan struct{}) error {
	global.App.Log.Println("Redis初始化成功")
	global.App.Log.Println("MySQL初始化成功")
	if err := queue.Init(); err != nil {
		return err
	}
	service.Init()
	return service.Start(stop)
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
