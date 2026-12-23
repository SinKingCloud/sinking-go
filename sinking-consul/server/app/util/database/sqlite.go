package database

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// NewSqlite 实例化一个sqlite连接
func NewSqlite(file string) *Database {
	db, err := gorm.Open(sqlite.Open(file), &gorm.Config{
		Logger: newLogger(),
	})
	if err != nil {
		return &Database{Db: db, DbError: fmt.Errorf("连接 SQLite 失败: %w", err)}
	}
	pool, err := db.DB()
	if err != nil {
		return &Database{Db: db, DbError: err}
	}
	// SQLite 同一时间只允许一个写事务。
	pool.SetMaxOpenConns(1)
	return &Database{Db: db}
}
