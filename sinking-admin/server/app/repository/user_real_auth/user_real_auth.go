package user_real_auth

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 实名认证仓储接口
type Interface interface {
	FindOrCreateByUserId(userId int64, tx ...*gorm.DB) (*model.UserRealAuth, error)
	UpdateById(id int64, data *UpdateRealAuth, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.UserRealAuth]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.UserRealAuth](db)}
}
