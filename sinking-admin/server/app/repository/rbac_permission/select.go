package rbac_permission

import (
	"server/app/model"
	"server/app/util/page"

	"gorm.io/plugin/dbresolver"
)

// SelectCodeNameMap 查询code name 映射
func (r *Repository) SelectCodeNameMap() (map[string]string, error) {
	var data []struct {
		Code string `gorm:"column:code" json:"code"`
		Name string `gorm:"column:name" json:"name"`
	}
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacPermission{}).
		Select("code", "name").
		Order("id ASC").
		Find(&data).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(data))
	for _, c := range data {
		result[c.Code] = c.Name
	}
	return result, nil
}

// SelectByCodes 根据标识集合查询权限
func (r *Repository) SelectByCodes(codes []string) ([]*model.RbacPermission, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var permissionList []*model.RbacPermission
	err := r.Database.BatchExecute(codes, 1000, func(batch interface{}) error {
		batchCodes := batch.([]string)
		var permissions []*model.RbacPermission
		err := r.Database.Db.Clauses(dbresolver.Write).
			Model(&model.RbacPermission{}).
			Where("code IN ?", batchCodes).
			Find(&permissions).Error
		if err != nil {
			return err
		}
		permissionList = append(permissionList, permissions...)
		return nil
	})
	return permissionList, err
}

// SelectByIds 根据ID集合查询权限
func (r *Repository) SelectByIds(ids []int64) ([]*model.RbacPermission, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var permissionList []*model.RbacPermission
	err := r.Database.BatchExecute(ids, 1000, func(batch interface{}) error {
		batchIds := batch.([]int64)
		var permissions []*model.RbacPermission
		err := r.Database.Db.Clauses(dbresolver.Write).
			Model(&model.RbacPermission{}).
			Where("id IN ?", batchIds).
			Find(&permissions).Error
		if err != nil {
			return err
		}
		permissionList = append(permissionList, permissions...)
		return nil
	})
	return permissionList, err
}

// Select 查询数据
func (r *Repository) Select(where *SelectPermission, queryPage *page.Query) (*page.Result[*model.RbacPermission], error) {
	query := r.Database.Db.Model(&model.RbacPermission{})
	if where != nil {
		if where.CreateTimeStart != nil {
			query = query.Where("create_time >= ?", *where.CreateTimeStart)
		}
		if where.CreateTimeEnd != nil {
			query = query.Where("create_time <= ?", *where.CreateTimeEnd)
		}
		if where.UpdateTimeStart != nil {
			query = query.Where("update_time >= ?", *where.UpdateTimeStart)
		}
		if where.UpdateTimeEnd != nil {
			query = query.Where("update_time <= ?", *where.UpdateTimeEnd)
		}
		if where.Code != nil {
			query = query.Where("code LIKE ?", "%"+*where.Code+"%")
		}
		if where.Path != nil {
			query = query.Where("path LIKE ?", "%"+*where.Path+"%")
		}
		if where.Name != nil {
			query = query.Where("name LIKE ?", "%"+*where.Name+"%")
		}
	}
	return r.Repository.SelectPage(query, queryPage)
}
