package node

import (
	"time"

	"server/app/enum/node_status"
	"server/app/model"
	"server/app/util/page"
	"server/app/util/str"

	"gorm.io/gorm"
)

// SelectAll 启动时加载全部节点，包含用于同步的删除记录。
func (r *Repository) SelectAll() (list []*model.Node, err error) {
	err = r.Database.Transaction(func(tx *gorm.DB) error {
		var rows []*model.Node
		if err := tx.Find(&rows).Error; err != nil {
			return err
		}
		list = rows[:0]
		byAddress := make(map[string]*model.Node, len(rows))
		duplicates := make(map[string]*model.Node)
		for _, item := range rows {
			if current := byAddress[item.Address]; current != nil {
				mergeNode(current, item)
				duplicates[item.Address] = current
				continue
			}
			byAddress[item.Address] = item
			list = append(list, item)
		}
		// 旧库允许同一地址出现在多个分组，只清理有冲突的地址。
		for address, item := range duplicates {
			if item.Status == node_status.Deleted && item.LastHeart > max(0, time.Time(item.UpdateTime.DateTime).Unix()) {
				// 删除后的新心跳视为重新注册。
				item.Status = node_status.Normal
				item.UpdateTime.DateTime = str.DateTime(time.Unix(item.LastHeart, 0))
			}
			if err := tx.Where("address = ? AND (`group` <> ? OR name <> ?)", address, item.Group, item.Name).
				Delete(&model.Node{}).Error; err != nil {
				return err
			}
			if err := tx.Model(&model.Node{}).Where("address = ?", address).
				Select("status", "update_time").Updates(item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

// mergeNode 注册信息按心跳选择，同秒按分组和名称定序；管理状态按版本独立合并。
func mergeNode(current, item *model.Node) {
	if item.LastHeart > current.LastHeart || item.LastHeart == current.LastHeart &&
		(item.Group > current.Group || item.Group == current.Group && item.Name > current.Name) {
		current.Group, current.Name = item.Group, item.Name
		current.LastHeart, current.OnlineStatus = item.LastHeart, item.OnlineStatus
		current.CreateTime = item.CreateTime
	}
	version := time.Time(item.UpdateTime.DateTime)
	previous := time.Time(current.UpdateTime.DateTime)
	if version.After(previous) || version.Equal(previous) && item.Status > current.Status {
		current.Status, current.UpdateTime = item.Status, item.UpdateTime
	}
}

// SelectInAddress 根据节点地址查询
func (r *Repository) SelectInAddress(addresses []string) (list []*model.Node, err error) {
	if len(addresses) == 0 {
		return nil, nil
	}
	err = r.Database.BatchExecute(addresses, 1000, func(batch interface{}) error {
		var batchList []*model.Node
		err = r.Database.Db.Model(&model.Node{}).
			Where("`address` IN ?", batch.([]string)).
			Where("status <> ?", node_status.Deleted).
			Find(&batchList).Error
		if err != nil {
			return err
		}
		list = append(list, batchList...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

// Select 查询数据
func (r *Repository) Select(where *SelectNode, queryPage *page.Query) (*page.Result[*model.Node], error) {
	query := r.Database.Db.Model(&model.Node{}).Where("status <> ?", node_status.Deleted)
	if where != nil {
		if where.Group != nil {
			query = query.Where("`group` = ?", *where.Group)
		}
		if where.Name != nil {
			query = query.Where("`name` = ?", *where.Name)
		}
		if where.OnlineStatus != nil {
			query = query.Where("`online_status` = ?", *where.OnlineStatus)
		}
		if where.Status != nil {
			query = query.Where("`status` = ?", *where.Status)
		}
		if where.CreateTimeStart != nil {
			query = query.Where("`create_time` >= ?", *where.CreateTimeStart)
		}
		if where.CreateTimeEnd != nil {
			query = query.Where("`create_time` <= ?", *where.CreateTimeEnd)
		}
		if where.UpdateTimeStart != nil {
			query = query.Where("`update_time` >= ?", *where.UpdateTimeStart)
		}
		if where.UpdateTimeEnd != nil {
			end, err := time.Parse(time.DateTime, *where.UpdateTimeEnd)
			if err != nil {
				return nil, err
			}
			query = query.Where("`update_time` < ?", end.Add(time.Second).Format(time.DateTime))
		}
		if where.Address != nil {
			query = query.Where("`address` LIKE ?", "%"+*where.Address+"%")
		}
		if where.Keyword != nil {
			keyword := "%" + *where.Keyword + "%"
			query = query.Where("(`group` LIKE ? OR `name` LIKE ? OR `address` LIKE ?)", keyword, keyword, keyword)
		}
	}
	return r.Repository.SelectPage(query, queryPage, "group", "name", "address")
}
