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
	config := global.App.Config
	db := database.NewMysql(
		strings.Split(config.GetString(constant.MysqlMaster), ","),
		strings.Split(config.GetString(constant.MysqlSlave), ","),
		config.GetString(constant.MysqlPort),
		config.GetString(constant.MysqlUser),
		config.GetString(constant.MysqlPwd),
		config.GetString(constant.MysqlName),
	)
	if db.DbError != nil {
		return errors.Join(fmt.Errorf("连接MySQL失败: %w", db.DbError), db.Close())
	}
	global.App.SetDataBase(db)
	global.App.Log.Println("MySQL初始化成功")
	return nil
}
