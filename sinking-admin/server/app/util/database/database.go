package database

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"reflect"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
)

// Database 数据库连接
type Database struct {
	Db      *gorm.DB
	DbError error
}

// Close 关闭默认连接池和读写分离的主从连接池。
func (d *Database) Close() error {
	if d == nil || d.Db == nil || d.Db.Config == nil {
		return nil
	}
	database, err := d.Db.DB()
	pools := map[*sql.DB]struct{}{database: {}}
	for _, plugin := range d.Db.Plugins {
		if resolver, ok := plugin.(*dbresolver.DBResolver); ok && resolver != nil && resolver.DB != nil {
			// 未配置从库时，读写可能复用同一个连接池。
			_ = resolver.Call(func(pool gorm.ConnPool) error {
				if db, ok := pool.(*sql.DB); ok {
					pools[db] = struct{}{}
				}
				return nil
			})
		}
	}
	for pool := range pools {
		if pool != nil {
			err = errors.Join(err, pool.Close())
		}
	}
	return err
}

// Transaction 事务执行
func (d *Database) Transaction(fc func(tx *gorm.DB) error) error {
	if d == nil || d.Db == nil {
		return gorm.ErrInvalidDB
	}
	return d.Db.Clauses(dbresolver.Write).Transaction(fc)
}

// BatchExecute	批量执行
func (d *Database) BatchExecute(slice interface{}, batchSize int, fn func(batch interface{}) error) error {
	val := reflect.ValueOf(slice)
	if val.Kind() != reflect.Slice {
		return nil
	}
	total := val.Len()
	if total == 0 {
		return nil
	}
	if batchSize <= 0 {
		batchSize = 1000
	}
	for i := 0; i < total; i += batchSize {
		end := i + batchSize
		if end > total {
			end = total
		}
		batch := val.Slice(i, end).Interface()
		if err := fn(batch); err != nil {
			return err
		}
	}
	return nil
}

// newLogger 实例化日志输出
func newLogger() logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), //io writer（日志输出的目标，前缀和日志包含的内容——译者注）
		logger.Config{
			SlowThreshold:             time.Second,   // 慢 SQL 阈值
			LogLevel:                  logger.Silent, // 日志级别
			IgnoreRecordNotFoundError: true,          // 忽略ErrRecordNotFound（记录未找到）错误
			Colorful:                  false,         // 禁用彩色打印
		},
	)
}
