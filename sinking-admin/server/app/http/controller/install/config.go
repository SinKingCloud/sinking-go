package install

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"server/app/constant"
)

// config 连接测试和安装共用参数，只保存选中驱动的配置。
type config struct {
	DatabaseOnly   bool   `json:"database_only" default:"false" label:"仅测试数据库"`
	MysqlOnly      bool   `json:"mysql_only" default:"false" label:"仅测试MySQL"`
	DatabaseDriver string `json:"database_driver" default:"mysql" validate:"oneof=mysql postgres" label:"数据库驱动"`
	MysqlMaster    string `json:"mysql_master" validate:"required_if=DatabaseDriver mysql" label:"MySQL主库地址"`
	MysqlSlave     string `json:"mysql_slave" label:"MySQL从库地址"`
	MysqlPort      int    `json:"mysql_port" validate:"required_if=DatabaseDriver mysql,omitempty,min=1,max=65535" label:"MySQL端口"`
	MysqlUser      string `json:"mysql_user" validate:"required_if=DatabaseDriver mysql" label:"MySQL用户名"`
	MysqlPwd       string `json:"mysql_pwd" label:"MySQL密码"`
	MysqlName      string `json:"mysql_name" validate:"required_if=DatabaseDriver mysql,max=64" label:"MySQL数据库名"`
	PostgresMaster string `json:"postgres_master" validate:"required_if=DatabaseDriver postgres" label:"PostgreSQL主库地址"`
	PostgresSlave  string `json:"postgres_slave" label:"PostgreSQL从库地址"`
	PostgresPort   int    `json:"postgres_port" validate:"required_if=DatabaseDriver postgres,omitempty,min=1,max=65535" label:"PostgreSQL端口"`
	PostgresUser   string `json:"postgres_user" validate:"required_if=DatabaseDriver postgres" label:"PostgreSQL用户名"`
	PostgresPwd    string `json:"postgres_pwd" label:"PostgreSQL密码"`
	PostgresName   string `json:"postgres_name" validate:"required_if=DatabaseDriver postgres" label:"PostgreSQL数据库名"`

	RedisHost string `json:"redis_host" validate:"required_if=DatabaseOnly false MysqlOnly false" label:"Redis地址"`
	RedisPort int    `json:"redis_port" validate:"required_if=DatabaseOnly false MysqlOnly false,omitempty,min=1,max=65535" label:"Redis端口"`
	RedisPwd  string `json:"redis_pwd" label:"Redis密码"`
	RedisDb   int    `json:"redis_db" validate:"min=0" label:"Redis库号"`

	QueueDriver string `json:"queue_driver" default:"redis" validate:"oneof=redis nats" label:"消息队列驱动"`
	NatsHost    string `json:"nats_host" validate:"required_if=QueueDriver nats DatabaseOnly false MysqlOnly false" label:"NATS地址"`
	NatsPort    int    `json:"nats_port" validate:"required_if=QueueDriver nats DatabaseOnly false MysqlOnly false,omitempty,min=1,max=65535" label:"NATS端口"`
	NatsUser    string `json:"nats_user" label:"NATS用户名"`
	NatsPwd     string `json:"nats_pwd" label:"NATS密码或令牌"`

	Account  string `json:"account" validate:"omitempty,alphanum,min=5,max=20" label:"登录账号"`
	Password string `json:"password" validate:"omitempty,min=6,max=20" label:"初始密码"`
}

func (f *config) settings() (map[string]any, error) {
	values := map[string]any{constant.DatabaseDriver: f.DatabaseDriver}
	if f.DatabaseDriver == constant.DriverPostgres {
		// PostgreSQL 对超长标识符会静默截断，建库前按字节检查。
		if len(f.PostgresName) > 63 || strings.ContainsRune(f.PostgresName, 0) {
			return nil, errors.New("PostgreSQL 数据库名不能超过 63 字节或包含空字符")
		}
		values[constant.PostgresMaster] = f.PostgresMaster
		values[constant.PostgresSlave] = f.PostgresSlave
		values[constant.PostgresPort] = f.PostgresPort
		values[constant.PostgresUser] = f.PostgresUser
		values[constant.PostgresPwd] = f.PostgresPwd
		values[constant.PostgresName] = f.PostgresName
	} else {
		values[constant.MysqlMaster] = f.MysqlMaster
		values[constant.MysqlSlave] = f.MysqlSlave
		values[constant.MysqlPort] = f.MysqlPort
		values[constant.MysqlUser] = f.MysqlUser
		values[constant.MysqlPwd] = f.MysqlPwd
		values[constant.MysqlName] = f.MysqlName
	}
	if !f.DatabaseOnly && !f.MysqlOnly {
		values[constant.RedisHost] = f.RedisHost
		values[constant.RedisPort] = f.RedisPort
		values[constant.RedisPwd] = f.RedisPwd
		values[constant.RedisDb] = f.RedisDb
		values[constant.QueueDriver] = f.QueueDriver
		if f.QueueDriver == constant.DriverNats {
			values[constant.NatsHost] = f.NatsHost
			values[constant.NatsPort] = f.NatsPort
			values[constant.NatsUser] = f.NatsUser
			values[constant.NatsPwd] = f.NatsPwd
		}
	}
	// 环境变量优先级更高，避免重启后连接到与测试时不同的服务。
	for key, value := range values {
		name := strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
		if env := os.Getenv(name); env != "" && env != fmt.Sprint(value) {
			return nil, fmt.Errorf("安装参数与环境变量 %s 不一致，请核对后重试", name)
		}
	}
	return values, nil
}
