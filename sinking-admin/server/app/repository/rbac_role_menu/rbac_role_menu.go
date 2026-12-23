package rbac_role_menu

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 角色菜单关联仓储接口
type Interface interface {
	Creates(data []*model.RbacRoleMenu, tx ...*gorm.DB) error
	DeleteByMenuIds(menuIds []int64, tx ...*gorm.DB) error
	DeleteByRoleIds(roleIds []int64, tx ...*gorm.DB) error
	SelectMenuIdsByRoleId(roleId int64) ([]int64, error)
	SelectRoleIdsByMenuIds(menuIds []int64) ([]int64, error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacRoleMenu]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacRoleMenu](db)}
}
