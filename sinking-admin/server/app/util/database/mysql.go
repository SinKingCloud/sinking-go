package database

import (
	"net"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewMysql 实例化一个MySQL连接
func NewMysql(host, port, user, pwd, database string) *Database {
	config := driver.NewConfig()
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(host, port)
	config.User = user
	config.Passwd = pwd
	config.DBName = database
	config.ParseTime = true
	config.Loc = time.Local
	config.ClientFoundRows = true
	config.Params = map[string]string{"charset": "utf8mb4"}
	config.Timeout = 10 * time.Second

	db, err := gorm.Open(mysql.Open(config.FormatDSN()), &gorm.Config{Logger: newLogger()})
	if err != nil {
		return &Database{Db: db, DbError: err}
	}
	sqlDB, err := db.DB()
	if err != nil {
		return &Database{Db: db, DbError: err}
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(10 * time.Minute)
	return &Database{Db: db}
}
