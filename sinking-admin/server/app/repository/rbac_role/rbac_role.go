package rbac_role

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 角色仓储接口
type Interface interface {
	Create(data *model.RbacRole, tx ...*gorm.DB) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindById(id int64) (*model.RbacRole, error)
	SelectByIds(ids []int64) ([]*model.RbacRole, error)
	SelectIdNameMap() (map[int64]string, error)
	Select(where *SelectRole, queryPage *page.Query) (*page.Result[*model.RbacRole], error)
	UpdateById(id int64, data *UpdateRole, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacRole]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacRole](db)}
}
