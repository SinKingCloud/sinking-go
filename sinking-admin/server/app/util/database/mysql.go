package database

import (
	"database/sql"
	"errors"
	"server/app/util/str"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// NewMysql 初始化 MySQL，支持多个主库和从库。
func NewMysql(master, slave []string, port, user, pwd, database string) *Database {
	tool := str.NewStrTool()
	master = tool.HostPorts(master, port)
	slave = tool.HostPorts(slave, port)
	if len(master) == 0 {
		return &Database{DbError: errors.New("MySQL主库地址不能为空")}
	}

	config := driver.NewConfig()
	config.Net = "tcp"
	config.User = user
	config.Passwd = pwd
	config.DBName = database
	config.ParseTime = true
	config.Loc = time.Local
	config.ClientFoundRows = true
	config.Timeout = 10 * time.Second
	if err := config.Apply(driver.Charset("utf8mb4", "")); err != nil {
		return &Database{DbError: err}
	}

	// 默认连接与读写分离插件复用第一个主库连接池。
	var pools []*sql.DB
	var sources, replicas []gorm.Dialector
	for i, addr := range append(master, slave...) {
		config.Addr = addr
		connector, err := driver.NewConnector(config)
		if err != nil {
			for _, pool := range pools {
				_ = pool.Close()
			}
			return &Database{DbError: err}
		}
		pool := sql.OpenDB(connector)
		pool.SetMaxIdleConns(10)
		pool.SetMaxOpenConns(50)
		pool.SetConnMaxLifetime(10 * time.Minute)
		pools = append(pools, pool)
		dialect := mysql.New(mysql.Config{Conn: pool})
		if i < len(master) {
			sources = append(sources, dialect)
		} else {
			replicas = append(replicas, dialect)
		}
	}

	db, err := gorm.Open(sources[0], &gorm.Config{Logger: newLogger()})
	if err == nil && (len(sources) > 1 || len(replicas) > 0) {
		err = db.Use(dbresolver.Register(dbresolver.Config{
			Sources:  sources,
			Replicas: replicas,
			Policy:   dbresolver.RandomPolicy{},
		}))
	}
	if err != nil {
		// 初始化失败时，插件可能尚未接管全部连接池。
		for _, pool := range pools {
			_ = pool.Close()
		}
	}
	return &Database{Db: db, DbError: err}
}
