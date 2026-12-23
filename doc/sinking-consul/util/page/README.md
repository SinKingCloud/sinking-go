# page 页码和游标分页数据结构

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/page)

从 `server/app/util/page` 导入。`Query` 在控制器、服务和仓储间传递分页条件。`Result[T]` 描述一页数据的 JSON 格式。本包不连接数据库，不排序、不截取切片，也不自动计算总数或下一页。

## 选择分页方式

| `Query` 字段 | 谁来填写 | 含义 |
| --- | --- | --- |
| `Page` | 调用方 | 大于 0 表示页码，从 1 开始。小于等于 0 表示游标 |
| `PageSize` | 调用方 | 每页条数，由仓储校验，要求 1～1000 |
| `OrderByField`、`OrderByType` | 调用方 | 排序字段和方向，例如 `id`、`desc` |
| `CursorId`、`CursorLastId` | 调用方 | 上一页末行的排序值、辅助定位值，首次请求均留空 |
| `HasMore` | 查询层 | 游标模式是否还有下一页 |
| `NextCursorId`、`NextCursorLastId` | 查询层 | 供客户端下次请求使用的排序值、辅助定位值 |

`q.IsCursor()` 等价于 `q != nil && q.Page <= 0`。`&page.Query{}` 对应游标模式，传 `nil` 给 `New` 则使用默认页码。直接调用仓储时需要非 nil 的查询对象。

## 构造并序列化两种结果

```go
package main

import (
	"encoding/json"
	"fmt"

	"server/app/util/page"
)

type Row struct {
	ID int64 `json:"id"`
}

func main() {
	rows := []Row{{ID: 108}, {ID: 103}}
	numbered := page.New(&page.Query{Page: 1, PageSize: 2}, 10, rows)
	cursor := page.New(&page.Query{
		PageSize:     2,
		OrderByField: "id",
		OrderByType:  "desc",
		HasMore:      true,
		NextCursorId: "103",
	}, 0, rows)

	for _, result := range []*page.Result[Row]{numbered, cursor} {
		data, err := json.Marshal(result)
		if err != nil {
			panic(err)
		}
		fmt.Println(string(data))
	}
}
```

第一个结果按页码分页。

```json
{"total":10,"page":1,"page_size":2,"list":[{"id":108},{"id":103}]}
```

第二个结果按游标分页。

```json
{"page_size":2,"list":[{"id":108},{"id":103}],"has_more":true,"next_cursor_id":"103"}
```

本例的游标按 ID 降序读取。客户端取下一页时传 `page=0&page_size=2&order_by_field=id&order_by_type=desc&cursor_id=103`，并保持原来的筛选条件。如果响应还有 `next_cursor_last_id`，也要作为 `cursor_last_id` 一起传回。游标是字符串，请原样传递，避免将大整数转为浮点数或截断时间精度。

[节点仓储](../../../../sinking-consul/server/app/repository/node/select.go) 把多列定位值编码到一个字符串中。例如按 `create_time` 排序时，`next_cursor_last_id` 包含 `group`、`name` 和 `address` 组成的 JSON 字符串数组。下一次请求仍把整串作为 `cursor_last_id` 传递。

## `New[T](query *Query, total int64, list []T) *Result[T]`

- 页码模式输出 `total`、`page`、`page_size`、`list`，即使 `total` 为 0 也保留。`query == nil` 时按第 1 页、每页 20 条构造。
- 游标模式忽略 `total`，总是输出 `has_more`。仅当 `HasMore` 为 true 才输出 `next_cursor_id`，此时若 `NextCursorLastId` 非空也会输出 `next_cursor_last_id`。本包不检查下一游标是否有效。
- 模式专属字段是指针，读取前要判断是否为 nil。`list == nil` 转为 `[]`。非 nil 切片直接复用。调用 `page.New[Row](nil, 0, nil)` 可构造空页。
- [context.ValidatePage](../context/README.md) 负责规范化 HTTP 输入。[repository.SelectPage](../repository/README.md) 会回填查询对象中的游标结果并调用 `New`，调用方可直接返回该结果。不要在多个并发请求间共享 `*Query`。

源码见 [query.go](../../../../sinking-consul/server/app/util/page/query.go)、[page.go](../../../../sinking-consul/server/app/util/page/page.go)。项目示例见 [操作日志控制器](../../../../sinking-consul/server/app/http/controller/admin/person/log.go)、[日志仓储](../../../../sinking-consul/server/app/repository/log/select.go)。
