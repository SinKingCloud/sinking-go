package node

import (
	"errors"

	"server/app/enum/node_status"
	"server/app/model"

	"gorm.io/gorm"
)

// FindByAddress 通过地址查询节点信息
func (r *Repository) FindByAddress(address string) (*model.Node, error) {
	var data *model.Node
	err := r.Database.Db.
		Model(&model.Node{}).
		Where("`address` = ?", address).
		Where("status <> ?", node_status.Deleted).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Group == "" || data.Name == "" || data.Address == "" {
		return nil, nil
	}
	return data, nil
}
