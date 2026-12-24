package admin

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 管理员仓储接口
type Interface interface {
	Create(data *model.Admin, tx ...*gorm.DB) error
	DeleteById(id int64, tx ...*gorm.DB) error
	ExistsByPhone(phone string) (bool, error)
	ExistsByEmail(email string) (bool, error)
	ExistsByAccount(account string) (bool, error)
	ExistsByAccountExceptId(account string, id int64) (bool, error)
	FindById(id int64, tx ...*gorm.DB) (*model.Admin, error)
	FindByIdentifier(identifier string) (*model.Admin, error)
	Select(where *SelectAdmin, queryPage *page.Query) (*page.Result[*Admin], error)
	UpdateById(id int64, data *UpdateAdmin, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Admin]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Admin](db)}
}
