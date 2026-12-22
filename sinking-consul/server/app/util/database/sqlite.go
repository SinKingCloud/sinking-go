package database

import (
	"errors"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// NewSqlite 实例化一个sqlite连接
func NewSqlite(file string) *Database {
	Db, DbError := gorm.Open(sqlite.Open(file), &gorm.Config{
		Logger: newLogger(),
	})
	if DbError != nil {
		return &Database{Db: Db, DbError: errors.New("sql connect error")}
	}
	pool, err := Db.DB()
	if err != nil {
		return &Database{Db: Db, DbError: err}
	}
	// SQLite 同一时间只允许一个写事务。
	pool.SetMaxOpenConns(1)
	return &Database{Db: Db}
}
