package node

import (
	"server/app/model"

	"gorm.io/gorm"
)

// Save 按地址更新变更节点，尚未落库的节点统一批量创建。
func (r *Repository) Save(nodes []*model.Node) error {
	return r.Database.Transaction(func(tx *gorm.DB) error {
		var created []*model.Node
		for _, node := range nodes {
			result := tx.Model(&model.Node{}).
				Where("address = ?", node.Address).
				Select("group", "name", "online_status", "status", "last_heart", "create_time", "update_time").
				Updates(node)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				created = append(created, node)
			}
		}
		if len(created) == 0 {
			return nil
		}
		return tx.CreateInBatches(created, 1000).Error
	})
}
