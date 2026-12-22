package cluster

import (
	"server/app/model"
)

// DeleteByAddress 按地址删除集群成员
func (r *Repository) DeleteByAddress(address string) (err error) {
	err = r.Database.Db.Where("address = ?", address).Delete(&model.Cluster{}).Error
	return
}
