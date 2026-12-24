package bootstrap

import (
	"strconv"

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
	db, _ := strconv.ParseInt(global.App.GetConfig(constant.RedisDb), 10, 64)
	client, err := redis.NewClient(
		global.App.GetConfig(constant.RedisHost),
		global.App.GetConfig(constant.RedisPort, "6379"),
		global.App.GetConfig(constant.RedisPwd),
		db,
	)
	if err != nil {
		return err
	}
	global.App.SetRedis(client).SetCache(client)
	if err := str.InitSnowWorker(client.GetClient()); err != nil {
		return err
	}
	return nil
}
