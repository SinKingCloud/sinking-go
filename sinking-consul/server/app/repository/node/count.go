package node

import (
	"server/app/enum/node_status"
	"server/app/model"
)

// CountByOnlineStatus 统计online_status数量
func (r *Repository) CountByOnlineStatus(onlineStatus int) (total int64, err error) {
	err = r.Database.Db.Model(&model.Node{}).
		Where("`online_status` = ?", onlineStatus).
		Where("status <> ?", node_status.Deleted).
		Count(&total).Error
	return
}

// CountAll 统计节点数量
func (r *Repository) CountAll() (total int64, err error) {
	err = r.Database.Db.Model(&model.Node{}).Where("status <> ?", node_status.Deleted).Count(&total).Error
	return
}
