package rbac_menu

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 菜单仓储接口
type Interface interface {
	Create(data *model.RbacMenu, tx ...*gorm.DB) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindByCode(code string) (*model.RbacMenu, error)
	FindById(id int64) (*model.RbacMenu, error)
	SelectByIds(ids []int64) ([]*model.RbacMenu, error)
	SelectByIdsWithStatusAndType(ids []int64, status int, types []int) ([]*model.RbacMenu, error)
	SelectAll() ([]*model.RbacMenu, error)
	SelectWithStatus(status int) ([]*model.RbacMenu, error)
	SelectWithType(types []int) ([]*model.RbacMenu, error)
	Select(where *SelectMenu, queryPage *page.Query) (*page.Result[*model.RbacMenu], error)
	SelectByParentIdWithStatusAndType(parentId int64, status int, types int) ([]*model.RbacMenu, error)
	UpdateById(id int64, data *UpdateMenu, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacMenu]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacMenu](db)}
}
