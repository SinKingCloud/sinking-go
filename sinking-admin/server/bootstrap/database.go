package bootstrap

import (
	"errors"
	"fmt"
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
	db := database.NewMysql(
		strings.Split(global.App.GetConfig(constant.MysqlMaster), ","),
		strings.Split(global.App.GetConfig(constant.MysqlSlave), ","),
		global.App.GetConfig(constant.MysqlPort, "3306"),
		global.App.GetConfig(constant.MysqlUser, "root"),
		global.App.GetConfig(constant.MysqlPwd),
		global.App.GetConfig(constant.MysqlName, "sinking_admin"),
	)
	if db.DbError != nil {
		return errors.Join(fmt.Errorf("连接MySQL失败: %w", db.DbError), db.Close())
	}
	global.App.SetDataBase(db)
	return nil
}
