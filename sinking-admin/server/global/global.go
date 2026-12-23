package global

import (
	"log"

	"server/app/util/cache"
	"server/app/util/daemon"
	"server/app/util/database"
	"server/app/util/redis"

	"github.com/spf13/viper"
)

type Application struct {
	Database *database.Database //数据库
	Config   *viper.Viper       //配置文件
	Cache    cache.Interface    //缓存系统
	Log      *log.Logger        //日志系统
	Redis    *redis.Client      //redis
	Daemon   *daemon.Daemon     //进程管理器
}
