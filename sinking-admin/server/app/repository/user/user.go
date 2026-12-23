package user

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 用户仓储接口
type Interface interface {
	Create(data *model.User) error
	ExistsByPhone(phone string) (bool, error)
	ExistsByEmail(email string) (bool, error)
	ExistsByAccount(account string) (bool, error)
	FindById(id int64) (*model.User, error)
	FindByIdentifier(identifier string) (*model.User, error)
	Select(where *SelectUser, queryPage *page.Query) (*page.Result[*User], error)
	UpdateById(id int64, data *UpdateUser, tx ...*gorm.DB) error
	UpdateByIds(ids []int64, data *UpdateUser) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*User]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*User](db)}
}
