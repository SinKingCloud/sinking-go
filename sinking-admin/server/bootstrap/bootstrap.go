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

// Load 数据库主库和 Redis 地址都已配置时才连接业务服务。
func Load() (installed bool, err error) {
	LoadLog()
	if err := mysql.SetLogger(global.App.Log); err != nil {
		return false, err
	}
	if err := LoadConf(); err != nil {
		return false, err
	}
	var master string
	switch global.App.GetConfig(constant.DatabaseDriver, constant.DriverMysql) {
	case constant.DriverMysql:
		master = constant.MysqlMaster
	case constant.DriverPostgres:
		master = constant.PostgresMaster
	default:
		return false, errors.New("不支持的数据库驱动，请使用 mysql 或 postgres")
	}
	if strings.TrimSpace(global.App.GetConfig(master)) == "" ||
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
	if global.App.Database.Db.Name() == constant.DriverPostgres {
		global.App.Log.Println("PostgreSQL初始化成功")
	} else {
		global.App.Log.Println("MySQL初始化成功")
	}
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
