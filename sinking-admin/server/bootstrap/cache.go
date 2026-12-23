package bootstrap

import (
	"server/app/constant"
	"server/app/util/redis"
	"server/app/util/str"
	"server/global"
)

// LoadCache 初始化缓存
func LoadCache() error {
	if global.App.Redis != nil {
		return nil
	}
	config := global.App.Config
	client, err := redis.NewClient(config.GetString(constant.RedisHost), config.GetString(constant.RedisPort), config.GetString(constant.RedisPwd), config.GetInt64(constant.RedisDb))
	if err != nil {
		return err
	}
	global.App.SetRedis(client).SetCache(client)
	if err := str.InitSnowWorker(client.GetClient()); err != nil {
		return err
	}
	global.App.Log.Println("Redis初始化成功")
	return nil
}
