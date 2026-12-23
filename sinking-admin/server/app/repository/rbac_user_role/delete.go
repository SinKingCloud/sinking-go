package rbac_user_role

import (
	"server/app/model"

	"gorm.io/gorm"
)

// DeleteByUserId 根据管理员ID删除管理员角色关联
func (r *Repository) DeleteByUserId(userId int64, tx ...*gorm.DB) error {
	if userId <= 0 {
		return nil
	}
	execute := func(db *gorm.DB) error {
		return db.
			Where("user_id = ?", userId).
			Delete(&model.RbacUserRole{}).Error
	}
	if len(tx) > 0 && tx[0] != nil {
		return execute(tx[0])
	}
	return execute(r.Database.Db)
}

// DeleteByUserIds 根据管理员ID集合删除管理员角色关联
func (r *Repository) DeleteByUserIds(userIds []int64, tx ...*gorm.DB) error {
	if len(userIds) == 0 {
		return nil
	}
	execute := func(db *gorm.DB) error {
		return r.Database.BatchExecute(userIds, 1000, func(batch interface{}) error {
			return db.
				Where("user_id IN ?", batch.([]int64)).
				Delete(&model.RbacUserRole{}).Error
		})
	}
	if len(tx) > 0 && tx[0] != nil {
		return execute(tx[0])
	}
	return r.Database.Transaction(func(tx *gorm.DB) error {
		return execute(tx)
	})
}
