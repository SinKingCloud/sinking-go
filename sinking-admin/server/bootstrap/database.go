package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"server/app/constant"
	"server/app/util/database"
	"server/global"
)

// LoadDatabase 初始化数据库
func LoadDatabase() error {
	if global.App.Database != nil {
		return nil
	}
	var db *database.Database
	switch global.App.GetConfig(constant.DatabaseDriver, constant.DriverMysql) {
	case constant.DriverMysql:
		db = database.NewMysql(
			strings.Split(global.App.GetConfig(constant.MysqlMaster), ","),
			strings.Split(global.App.GetConfig(constant.MysqlSlave), ","),
			global.App.GetConfig(constant.MysqlPort, "3306"),
			global.App.GetConfig(constant.MysqlUser, "root"),
			global.App.GetConfig(constant.MysqlPwd),
			global.App.GetConfig(constant.MysqlName, "sinking_admin"),
		)
	case constant.DriverPostgres:
		db = OpenPostgres(
			strings.Split(global.App.GetConfig(constant.PostgresMaster), ","),
			strings.Split(global.App.GetConfig(constant.PostgresSlave), ","),
			global.App.GetConfig(constant.PostgresPort, "5432"),
			global.App.GetConfig(constant.PostgresUser, "postgres"),
			global.App.GetConfig(constant.PostgresPwd),
			global.App.GetConfig(constant.PostgresName, "sinking_admin"),
		)
	default:
		return errors.New("不支持的数据库驱动，请使用 mysql 或 postgres")
	}
	if db.DbError != nil {
		return errors.Join(fmt.Errorf("连接数据库失败: %w", db.DbError), db.Close())
	}
	global.App.SetDataBase(db)
	return nil
}

// OpenPostgres 安装测试、建库和启动共用 Cloud 的连接器，按 PostgreSQL 连接串规则引用参数。
func OpenPostgres(master, slave []string, port, user, pwd, name string) *database.Database {
	// pgx 的连接超时覆盖握手阶段，保留部署环境已有的设置。
	if os.Getenv("PGCONNECT_TIMEOUT") == "" {
		if err := os.Setenv("PGCONNECT_TIMEOUT", "5"); err != nil {
			return &database.Database{DbError: err}
		}
	}
	escape := strings.NewReplacer(`\`, `\\`, "'", `\'`)
	quote := func(value string) string {
		return "'" + escape.Replace(value) + "'"
	}
	hosts := func(nodes []string) []string {
		var result []string
		for _, node := range nodes {
			if host := strings.Trim(strings.TrimSpace(node), "[]"); host != "" {
				result = append(result, quote(host))
			}
		}
		return result
	}
	return database.NewPostgresSql(hosts(master), hosts(slave), port, quote(user), quote(pwd), quote(name))
}
