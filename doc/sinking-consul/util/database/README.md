# database SQLite 连接、事务与分批处理

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/database)

使用 `server/app/util/database` 中的 `*database.Database` 管理 SQLite 连接。服务内复用 `global.App.Database`，仓储通过 `db.Db` 构建 GORM 查询，见 [节点仓储](../../../../sinking-consul/server/app/repository/node/select.go)。

## 初始化

[bootstrap.LoadDatabase](../../../../sinking-consul/server/bootstrap/database.go) 创建数据目录并打开 [`./data/server/server.db`](../../../../sinking-consul/server/app/constant/path.go)。启动时在同一事务中执行嵌入的[建表脚本](../../../../sinking-consul/server/public/sql/install.sql)，补齐缺失的表和索引，成功后才设置全局实例。

`NewSqlite(file string) *Database` 接收文件路径或 `":memory:"`，使用 `github.com/glebarez/sqlite` 驱动，GORM 日志级别为 `Silent`。独立调用时自行准备父目录和表结构。先检查 `db.DbError`，成功后再使用 `db.Db`（`*gorm.DB`）。连接失败时 `Db` 也可能非空。

构造函数把连接池的最大打开连接数设为 **1**。事务会占用这个连接，回调中必须用传入的 `tx` 完成读写。若此时又通过外层 `db.Db` 发起查询，查询可能一直等不到空闲连接。

## 示例

下面的示例使用临时内存库验证分批写入，关闭连接后数据即释放。实际服务的分批操作可参考 [按地址删除节点](../../../../sinking-consul/server/app/repository/node/delete.go)。

```go
package example

import (
	"errors"

	"server/app/util/database"

	"gorm.io/gorm"
)

type Task struct {
	ID   int64 `gorm:"primaryKey"`
	Name string
}

func SaveTasks(db *database.Database, tasks []Task) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return db.BatchExecute(tasks, 200, func(batch interface{}) error {
			rows := batch.([]Task)
			return tx.Create(&rows).Error
		})
	})
}

func TryStore() (err error) {
	db := database.NewSqlite(":memory:")
	defer func() { err = errors.Join(err, db.Close()) }()
	if db.DbError != nil {
		return db.DbError
	}
	if err := db.Db.AutoMigrate(&Task{}); err != nil {
		return err
	}
	return SaveTasks(db, []Task{{Name: "导入"}, {Name: "归档"}})
}
```

## 事务、批次与关闭

- `Transaction(func(tx *gorm.DB) error) error` 由 GORM 管理事务。回调返回 nil 时尝试提交，返回错误时回滚。调用方还需检查事务返回的错误。接收者或 `Db` 为 nil 时返回 `gorm.ErrInvalidDB`。
- `BatchExecute(slice interface{}, batchSize int, fn func(interface{}) error) error` 按原顺序同步处理，最后一批可以不足指定大小。`batchSize <= 0` 时取 1000。非切片、切片指针或空切片直接返回 nil，不执行回调。
- 每批保留原切片类型并共用底层数组。任一批返回错误即停止，`BatchExecute` 自身不会回滚已完成的操作。示例把各批次放入同一事务，任一批写入失败时整体回滚。
- `Close() error` 关闭底层 SQL 连接池，接收者、`Db` 或 `Db.Config` 为 nil 时直接返回 nil。独立创建的实例由创建方关闭，共享实例由 [bootstrap.Close](../../../../sinking-consul/server/bootstrap/bootstrap.go) 在退出时统一释放。

源码见 [database.go](../../../../sinking-consul/server/app/util/database/database.go) 和 [sqlite.go](../../../../sinking-consul/server/app/util/database/sqlite.go)。分页查询见 [repository](../repository/README.md)。
