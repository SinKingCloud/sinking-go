# repository GORM 泛型分页查询

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/repository)

从 `server/app/util/repository` 导入。业务仓储负责选择模型、限制可见数据和追加筛选条件。本包基于这条 GORM 查询处理排序、总数、翻页和游标，返回 [page.Result](../page/README.md)。

## 创建仓储并读取一页

1. 用 `NewRepository[T](db *database.Database) *Repository[T]` 创建仓储，`T` 是列表元素类型，可用模型结构体或指针。`db` 应为已检查 `DbError` 的 [database](../database/README.md) 实例。
2. 每次从 `db.Db` 重新构建查询，显式调用 `Model(&Model{})`。仅指定 `Table` 不会提供本包所需的模型字段信息。
3. 调用 `SelectPage(query *gorm.DB, queryPage *page.Query, customCursorLastField ...string) (*page.Result[T], error)`。HTTP 接口可通过 [context.ValidatePage](../context/README.md) 生成带排序白名单的分页参数，后台任务则自行指定页大小和排序字段。

```go
package example

import (
	"context"
	"time"

	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"
)

type Event struct {
	ID         int64 `gorm:"primaryKey"`
	ProjectID  int64
	CreateTime time.Time
}

func ReadEvents(ctx context.Context, db *database.Database, projectID int64,
	q *page.Query) (*page.Result[Event], error) {
	repo := repository.NewRepository[Event](db)
	query := db.Db.WithContext(ctx).Model(&Event{}).
		Where("project_id = ?", projectID)
	return repo.SelectPage(query, q)
}

func FirstPage(ctx context.Context, db *database.Database,
	projectID int64) (*page.Result[Event], error) {
	return ReadEvents(ctx, db, projectID, &page.Query{
		Page: 1, PageSize: 20,
		OrderByField: "id", OrderByType: "desc",
	})
}

func WalkEvents(ctx context.Context, db *database.Database,
	projectID int64, visit func([]Event) error) error {
	q := &page.Query{
		Page: 0, PageSize: 100,
		OrderByField: "create_time", OrderByType: "desc",
	}
	for {
		result, err := ReadEvents(ctx, db, projectID, q)
		if err != nil {
			return err
		}
		if len(result.List) > 0 {
			if err := visit(result.List); err != nil {
				return err
			}
		}
		if result.HasMore == nil || !*result.HasMore {
			return nil
		}
		// create_time 与定位字段 id 不同，因此需要同时传两个值。
		q.CursorId, q.CursorLastId = q.NextCursorId, q.NextCursorLastId
	}
}
```

示例要求 `events` 表已存在、`visit` 非 nil。业务代码可以像 [节点仓储](../../../../sinking-consul/server/app/repository/node/node.go) 那样嵌入泛型仓储，复用 `Database` 字段，在 [Select](../../../../sinking-consul/server/app/repository/node/select.go) 中追加条件后转交 `SelectPage`。

## 两种查询的区别

| 条件 | 执行过程 | 返回结果 |
| --- | --- | --- |
| `Page > 0` | 先统计总数，再按 `(Page-1) * PageSize` 偏移读取 | `Total`、`Page`、`PageSize`、`List` |
| `Page <= 0` | 不统计总数，多取一条判断是否有后续数据，截断后取本页末行生成游标 | `HasMore`、`PageSize`、`List`，有下一页时附带游标 |

空结果的 `List` 是空切片。页码偏移超过 500000 时返回“分页位置过深，请使用游标分页”。统计和列表查询不自动放在同一快照中。游标跨页也不保证数据静止，遍历中改变排序值可能影响结果。

## 排序和下一页

`OrderByField` 必须能由 GORM 的 `LookUpField` 解析到模型字段，可用字段名或列名。`OrderByType` 忽略大小写，仅 `asc` 表示升序，其余按降序。定位字段默认取模型的所有主键列。传入 `customCursorLastField` 后，仓储改用指定的列，并按数据库列名去重。主排序字段排在最前，其余列沿用传入顺序和同一排序方向。这组排序会替换查询已有的排序。即使使用页码，模型也要能解析全部字段。

游标首批两个输入均留空，后续保持筛选条件、排序字段、方向及定位字段不变。

| 排序 / 定位 | 下一批如何传参 |
| --- | --- |
| `id` / `id` | `CursorId` 取 `NextCursorId`，`CursorLastId` 必须为空 |
| `create_time` / `id` | 同时将 `NextCursorId`、`NextCursorLastId` 赋给 `CursorId`、`CursorLastId` |
| `create_time` / `group, name, address` | 同时回传两个游标，`CursorLastId` 是三个定位值组成的 JSON 字符串数组，整串透传 |

例如按 `create_time DESC, id DESC` 排序，同一时间创建的多行按 ID 再排序。若本页末行为时间 `t`、ID `42`，下批取时间早于 `t` 或时间相同且 ID 小于 42 的记录。定位列应稳定、非空，组合后能唯一标识记录。

[节点列表](../../../../sinking-consul/server/app/repository/node/select.go) 使用 `repo.SelectPage(query, q, "group", "name", "address")`。按 `create_time` 排序时，`NextCursorLastId` 例如 `["prod","gateway","10.0.0.1:8080"]`。若改按 `group` 排序，分组值移到 `NextCursorId`，去重后的 `NextCursorLastId` 只保留名称和地址。传输时保留原字符串及字段顺序。

下一游标从返回的 `T` 中提取。`driver.Valuer` 先取数据库值，`time.Time` 输出 RFC3339Nano，`[]byte` 转字符串，其他值用 `fmt.Sprint`。客户端应原样回传字符串，不自行转换精度。若用 `Select` 缩减列，仍需实际查出排序列和定位列，否则可能读到零值。避免以 NULL 或空字符串作为游标键。

## 常见错误

- 仓储、数据库、查询或分页参数为空，或 `PageSize` 超出 1～1000 时返回 `gorm.ErrInvalidData`。
- 未指定模型、排序列或定位列不存在、游标组合不正确或值无法转换时返回对应的分页错误。统计、查询或取数据库值失败也会返回 error。
- 生成下一游标时，如果结果类型未映射排序或定位列，会报“分页结果缺少排序字段”。只有存在下一页才会走到这一步，测试时应准备多于一页的数据。
- `SelectPage` 会重置并回填 `queryPage.HasMore`、`NextCursorId`、`NextCursorLastId`，不会自动移动输入游标。每个请求单独创建 `*page.Query`，出错时不要继续读取其中的结果字段。

源码见 [repository.go](../../../../sinking-consul/server/app/util/repository/repository.go)、[page.go](../../../../sinking-consul/server/app/util/repository/page.go)。
