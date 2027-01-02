package install

import (
	"strconv"

	"server/app/constant"
	"server/app/util/context"
	"server/app/util/queue"
	"server/bootstrap"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Test 使用临时连接测试所选服务，不建库、不创建消息流。
func Test(c *context.Context) {
	var form config
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if _, err := form.settings(); err != nil {
		c.Error(err.Error())
		return
	}
	missing, err := form.testDatabase()
	if err != nil {
		c.Error(err.Error())
		return
	}
	if form.DatabaseOnly || form.MysqlOnly {
		c.SuccessWithData("数据库连接成功", sinking_web.H{"create_database": missing})
		return
	}
	client, err := bootstrap.OpenRedis(form.RedisHost, strconv.Itoa(form.RedisPort), form.RedisPwd, int64(form.RedisDb))
	if err != nil {
		c.Error("Redis 连接失败，请检查地址、端口、密码和库号")
		return
	}
	defer client.Close()
	if form.QueueDriver == constant.DriverNats {
		if err := queue.TestNats(form.NatsHost, strconv.Itoa(form.NatsPort), form.NatsUser, form.NatsPwd); err != nil {
			c.Error(err.Error())
			return
		}
	}
	c.SuccessWithData("数据库、缓存和消息队列连接成功", sinking_web.H{"create_database": missing})
}
