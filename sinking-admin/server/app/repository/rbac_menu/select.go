package rbac_menu

import (
	"server/app/model"
	"server/app/util/page"
)

// SelectByIds 根据菜单ID集合查询
func (r *Repository) SelectByIds(ids []int64) ([]*model.RbacMenu, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var menuList []*model.RbacMenu
	err := r.Database.BatchExecute(ids, 1000, func(batch interface{}) error {
		batchIds := batch.([]int64)
		var menus []*model.RbacMenu
		err := r.Database.Db.
			Model(&model.RbacMenu{}).
			Where("id IN ?", batchIds).
			Find(&menus).Error
		if err != nil {
			return err
		}
		menuList = append(menuList, menus...)
		return nil
	})
	return menuList, err
}

// SelectAll 查询全部菜单数据
func (r *Repository) SelectAll() ([]*model.RbacMenu, error) {
	var menus []*model.RbacMenu
	err := r.Database.Db.
		Model(&model.RbacMenu{}).
		Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

// SelectWithStatus 根据状态查询全部菜单数据
func (r *Repository) SelectWithStatus(status int) ([]*model.RbacMenu, error) {
	var menus []*model.RbacMenu
	err := r.Database.Db.
		Model(&model.RbacMenu{}).
		Where("status = ?", status).
		Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

// SelectByIdsWithStatusAndType 根据菜单ID集合状态和类型查询
func (r *Repository) SelectByIdsWithStatusAndType(ids []int64, status int, types []int) ([]*model.RbacMenu, error) {
	if len(ids) == 0 || len(types) == 0 {
		return nil, nil
	}
	var menuList []*model.RbacMenu
	err := r.Database.BatchExecute(ids, 1000, func(batch interface{}) error {
		batchIds := batch.([]int64)
		var menus []*model.RbacMenu
		err := r.Database.Db.
			Model(&model.RbacMenu{}).
			Where("id IN ? AND status = ? AND type IN ?", batchIds, status, types).
			Find(&menus).Error
		if err != nil {
			return err
		}
		menuList = append(menuList, menus...)
		return nil
	})
	return menuList, err
}

// SelectByParentIdWithStatusAndType 根据菜单父级ID和类型查询子项
func (r *Repository) SelectByParentIdWithStatusAndType(parentId int64, status int, types int) ([]*model.RbacMenu, error) {
	var menus []*model.RbacMenu
	err := r.Database.Db.
		Model(&model.RbacMenu{}).
		Where("parent_id = ? AND status = ? AND type = ?", parentId, status, types).
		Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

// SelectWithType 根据菜单父级ID和类型查询子项
func (r *Repository) SelectWithType(types []int) ([]*model.RbacMenu, error) {
	var menus []*model.RbacMenu
	err := r.Database.Db.
		Model(&model.RbacMenu{}).
		Where("type IN ?", types).
		Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return menus, nil
}

// Select 查询菜单数据
func (r *Repository) Select(where *SelectMenu, queryPage *page.Query) (*page.Result[*model.RbacMenu], error) {
	query := r.Database.Db.Model(&model.RbacMenu{})
	if where != nil {
		if where.ParentId != nil {
			query = query.Where("parent_id = ?", *where.ParentId)
		}
		if where.Type != nil {
			query = query.Where("type = ?", *where.Type)
		}
		if where.Status != nil {
			query = query.Where("status = ?", *where.Status)
		}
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
		if where.Name != nil {
			query = query.Where("name LIKE ?", "%"+*where.Name+"%")
		}
		if where.Icon != nil {
			query = query.Where("icon LIKE ?", "%"+*where.Icon+"%")
		}
	}
	return r.Repository.SelectPage(query, queryPage)
}
