package database

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"slices"
	"strings"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// NewMysql 实例化一个mysql连接
func NewMysql(master []string, slave []string, port string, user string, pwd string, database string) *Database {
	db := &Database{}
	var sources, replicas []gorm.Dialector
	var pools []*sql.DB
	// 主从注册失败时，GORM 尚未接管全部连接池。
	defer func() {
		if db.DbError != nil {
			for _, pool := range pools {
				_ = pool.Close()
			}
		}
	}()

	config := driver.NewConfig()
	config.User = user
	config.Passwd = pwd
	config.DBName = database
	config.ParseTime = true
	config.Loc = time.Local
	config.Timeout = 5 * time.Second
	if db.DbError = config.Apply(driver.Charset("utf8mb4", "")); db.DbError != nil {
		return db
	}
	for i, host := range slices.Concat(master, slave) {
		host = strings.Trim(strings.TrimSpace(host), "[]")
		if host == "" {
			continue
		}
		config.Addr = net.JoinHostPort(host, port)
		connector, err := driver.NewConnector(config)
		if err != nil {
			db.DbError = err
			return db
		}
		pool := sql.OpenDB(connector)
		pools = append(pools, pool)
		// 只限制首次连接与握手时间，不限制业务 SQL 的执行时间。
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		db.DbError = pool.PingContext(ctx)
		cancel()
		if db.DbError != nil {
			return db
		}
		pool.SetMaxIdleConns(1000)
		pool.SetMaxOpenConns(10000)
		pool.SetConnMaxLifetime(10 * time.Minute)
		node := mysql.New(mysql.Config{Conn: pool})
		if i < len(master) {
			sources = append(sources, node)
		} else {
			replicas = append(replicas, node)
		}
	}
	if len(sources) == 0 {
		db.DbError = errors.New("master is empty")
		return db
	}
	db.Db, db.DbError = gorm.Open(sources[0], &gorm.Config{
		Logger:               newLogger(),
		DisableAutomaticPing: true,
	})
	if db.DbError == nil && (len(sources) > 1 || len(replicas) > 0) {
		db.DbError = db.Db.Use(dbresolver.Register(dbresolver.Config{
			Sources:  sources,
			Replicas: replicas,
			Policy:   dbresolver.RandomPolicy{},
		}))
	}
	return db
}
