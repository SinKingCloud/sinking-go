package rbac_menu_permission

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 菜单权限关联仓储接口
type Interface interface {
	Creates(data []*model.RbacMenuPermission, tx ...*gorm.DB) error
	DeleteByMenuIds(menuIds []int64, tx ...*gorm.DB) error
	DeleteByPermissionCodes(permissionCodes []string, tx ...*gorm.DB) error
	SelectPermissionCodesByMenuId(menuId int64) ([]string, error)
	SelectPermissionCodesByMenuIds(menuIds []int64) ([]string, error)
	SelectMenuIdsByPermissionCodes(permissionCodes []string) ([]int64, error)
	SelectByMenuIds(menuIds []int64) ([]*model.RbacMenuPermission, error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacMenuPermission]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacMenuPermission](db)}
}
