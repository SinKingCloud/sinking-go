package bootstrap

import (
	"os"
	"strings"

	"server/app/constant"
	"server/app/util/database"
	"server/global"
	"server/public"

	"gorm.io/gorm"
)

// LoadDatabase 初始化数据库
func LoadDatabase() {
	if global.App.Database != nil {
		return
	}
	if err := os.MkdirAll(constant.ServerDataPath, 0755); err != nil {
		panic(err)
	}
	db := database.NewSqlite(constant.DBFile)
	if db.DbError != nil {
		panic(db.DbError)
	}
	// 仅补齐缺失的表和索引，保留已有数据。
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, sql := range strings.Split(public.Sql, ";") {
			if sql = strings.TrimSpace(sql); sql != "" {
				if err := tx.Exec(sql).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		_ = db.Close()
		panic(err)
	}
	global.App.SetDataBase(db)
}
