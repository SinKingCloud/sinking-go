package bootstrap

import (
	"strconv"
	"strings"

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
	client, err := OpenRedis(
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

// OpenRedis 安装测试和启动共用，IPv6 地址可以带方括号或直接填写。
func OpenRedis(host, port, pwd string, db int64) (*redis.Client, error) {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return redis.NewClient(host, port, pwd, db)
}
