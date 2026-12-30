package install

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"server/app/constant"
	"server/app/util/context"
	"server/app/util/database"
	"server/app/util/redis"

	"github.com/SinKingCloud/sinking-go/sinking-web"
	"github.com/go-sql-driver/mysql"
)

// Test 使用临时连接检查 MySQL 和 Redis，不初始化业务服务。
func Test(c *context.Context) {
	var form struct {
		MysqlOnly   bool   `json:"mysql_only" default:"false" label:"仅测试MySQL"`
		MysqlMaster string `json:"mysql_master" default:"" validate:"required" label:"MySQL主库地址"`
		MysqlSlave  string `json:"mysql_slave" default:"" label:"MySQL从库地址"`
		MysqlPort   int    `json:"mysql_port" default:"0" validate:"min=1,max=65535" label:"MySQL端口"`
		MysqlUser   string `json:"mysql_user" default:"" validate:"required" label:"MySQL用户名"`
		MysqlPwd    string `json:"mysql_pwd" default:"" label:"MySQL密码"`
		MysqlName   string `json:"mysql_name" default:"" validate:"required,max=64" label:"数据库名"`
		RedisHost   string `json:"redis_host" default:"" validate:"required_unless=MysqlOnly true" label:"Redis地址"`
		RedisPort   int    `json:"redis_port" default:"0" validate:"required_unless=MysqlOnly true,omitempty,min=1,max=65535" label:"Redis端口"`
		RedisPwd    string `json:"redis_pwd" default:"" label:"Redis密码"`
		RedisDb     int    `json:"redis_db" default:"0" validate:"min=0" label:"Redis库号"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	settings := map[string]any{
		constant.MysqlMaster: form.MysqlMaster,
		constant.MysqlSlave:  form.MysqlSlave,
		constant.MysqlPort:   form.MysqlPort,
		constant.MysqlUser:   form.MysqlUser,
		constant.MysqlPwd:    form.MysqlPwd,
		constant.MysqlName:   form.MysqlName,
	}
	if !form.MysqlOnly {
		settings[constant.RedisHost] = form.RedisHost
		settings[constant.RedisPort] = form.RedisPort
		settings[constant.RedisPwd] = form.RedisPwd
		settings[constant.RedisDb] = form.RedisDb
	}
	for key, value := range settings {
		name := strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
		if env := os.Getenv(name); env != "" && env != fmt.Sprint(value) {
			c.Error(fmt.Sprintf("安装参数与环境变量 %s 不一致，请核对后重试", name))
			return
		}
	}
	// 逐个测试主从节点，检查完立即关闭临时连接。
	hosts := strings.Split(form.MysqlMaster, ",")
	if form.MysqlSlave != "" {
		hosts = append(hosts, strings.Split(form.MysqlSlave, ",")...)
	}
	missing := false
	for i, host := range hosts {
		db := database.NewMysql([]string{host}, nil, strconv.Itoa(form.MysqlPort), form.MysqlUser, form.MysqlPwd, form.MysqlName)
		_ = db.Close()
		if db.DbError == nil {
			continue
		}
		if dbErr, ok := errors.AsType[*mysql.MySQLError](db.DbError); !ok || dbErr.Number != 1049 {
			c.Error("连接 MySQL 失败，请检查主从地址、端口、账号密码和数据库权限")
			return
		}
		if i > 0 && !missing {
			c.Error("其他 MySQL 节点缺少目标数据库，请检查主从同步")
			return
		}
		missing = true
	}
	if form.MysqlOnly {
		c.SuccessWithData("MySQL 连接成功", sinking_web.H{"create_database": missing})
		return
	}
	client, err := redis.NewClient(form.RedisHost, strconv.Itoa(form.RedisPort), form.RedisPwd, int64(form.RedisDb))
	if err != nil {
		c.Error("Redis 连接失败，请检查地址、端口、密码和库号")
		return
	}
	defer client.Close()
	c.SuccessWithData("MySQL 和 Redis 连接成功", sinking_web.H{
		"create_database": missing,
	})
}
