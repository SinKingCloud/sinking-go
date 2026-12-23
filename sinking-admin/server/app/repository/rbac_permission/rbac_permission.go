package rbac_permission

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 权限仓储接口
type Interface interface {
	Create(data *model.RbacPermission) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindByPath(path string) (*model.RbacPermission, error)
	FindByCode(code string) (*model.RbacPermission, error)
	Save(permissions []*model.RbacPermission) error
	SelectCodeNameMap() (map[string]string, error)
	SelectByCodes(codes []string) ([]*model.RbacPermission, error)
	SelectByIds(ids []int64) ([]*model.RbacPermission, error)
	Select(where *SelectPermission, queryPage *page.Query) (*page.Result[*model.RbacPermission], error)
	UpdateByIds(ids []int64, data *UpdatePermission) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacPermission]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacPermission](db)}
}
