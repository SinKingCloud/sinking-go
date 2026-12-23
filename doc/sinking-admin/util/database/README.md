# database MySQL 连接、事务与分批处理

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/database)

使用 `server/app/util/database` 中的 `*database.Database` 管理 MySQL 连接。服务内复用 `global.App.Database`，仓储通过 `db.Db` 构建 GORM 查询，见 [文件仓储](../../../../sinking-admin/server/app/repository/file/file.go)。

## 初始化

[bootstrap.LoadDatabase](../../../../sinking-admin/server/bootstrap/database.go) 从[本地配置](../../../../sinking-admin/server/bootstrap/conf.go) 读取 `mysql.host`、`mysql.port`、`mysql.user`、`mysql.pwd`、`mysql.name`。表结构见 [MySQL 脚本](../../../../sinking-admin/server/public/sql/install.sql)。构造函数只建立连接，不会自动建表。

`NewMysql(host, port, user, pwd, database string) *Database` 接收一个主机和独立的端口字符串。独立工具自行创建连接时，先检查 `db.DbError`，成功后再使用 `db.Db`（`*gorm.DB`）。连接失败时 `Db` 也可能非空。

| 设置 | 默认行为 |
| --- | --- |
| 连接 | 通过 TCP 连接，拨号超时 10 秒，字符集为 `utf8mb4`。 |
| 时间 | `ParseTime=true`，按 `time.Local` 读取日期和时间。 |
| 更新行数 | `ClientFoundRows=true`，UPDATE 的 `RowsAffected` 按匹配行计数，即使字段值未变化也可能大于 0。 |
| 连接池 | 最多 50 个打开连接、10 个空闲连接，最长生命周期 10 分钟。 |
| 日志 | GORM 日志级别为 `Silent`。查询和写入后要检查 `.Error`。 |

## 示例

[管理员角色仓储](../../../../sinking-admin/server/app/repository/admin_role/create.go) 在同一事务中分批写入多条关联。以下函数接收已经初始化的数据库，每批最多 200 条。如果某批插入失败，例如主键重复，事务会回滚此前的批次。

```go
package example

import (
	"server/app/model"
	"server/app/util/database"

	"gorm.io/gorm"
)

func SaveRoles(db *database.Database, roles []*model.AdminRole) error {
	if len(roles) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return db.BatchExecute(roles, 200, func(batch interface{}) error {
			rows := batch.([]*model.AdminRole)
			return tx.Create(&rows).Error
		})
	})
}
```

## 事务、批次与关闭

- `Transaction(func(tx *gorm.DB) error) error` 由 GORM 管理事务。回调返回 nil 时尝试提交，返回错误时回滚。调用方还需检查事务返回的错误。接收者或 `Db` 为 nil 时返回 `gorm.ErrInvalidDB`。事务内所有读写都使用 `tx`，通过外层 `db.Db` 发出的语句不在该事务内。
- `BatchExecute(slice interface{}, batchSize int, fn func(interface{}) error) error` 按原顺序同步处理，最后一批可以不足指定大小。`batchSize <= 0` 时取 1000。非切片、切片指针或空切片直接返回 nil，不执行回调。
- 每批保留原切片类型并共用底层数组。任一批返回错误即停止，`BatchExecute` 自身不会回滚已完成的操作。分批更新可参考 [文件状态更新](../../../../sinking-admin/server/app/repository/file/update.go)。
- `Close() error` 关闭底层 SQL 连接池，接收者、`Db` 或 `Db.Config` 为 nil 时直接返回 nil。独立创建的实例由创建方关闭，也要处理连接失败时的清理。共享实例由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 在退出时统一释放。

源码见 [database.go](../../../../sinking-admin/server/app/util/database/database.go) 和 [mysql.go](../../../../sinking-admin/server/app/util/database/mysql.go)。分页查询见 [repository](../repository/README.md)。
