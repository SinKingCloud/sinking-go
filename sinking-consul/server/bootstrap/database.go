package bootstrap

import (
	"errors"
	"os"
	"strings"

	"server/app/constant"
	"server/app/util/database"
	"server/global"
	"server/public"

	"gorm.io/gorm"
)

// LoadDatabase 初始化数据库
func LoadDatabase() error {
	if global.App.Database != nil {
		return nil
	}
	if err := os.MkdirAll(constant.ServerDataPath, 0755); err != nil {
		return err
	}
	db := database.NewSqlite(constant.DBFile)
	if db.DbError != nil {
		return errors.Join(db.DbError, db.Close())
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
		return errors.Join(err, db.Close())
	}
	global.App.SetDataBase(db)
	return nil
}
