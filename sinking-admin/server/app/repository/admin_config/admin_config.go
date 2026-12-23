package admin_config

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 管理员配置仓储接口
type Interface interface {
	DeleteByAdminId(adminId int64, tx ...*gorm.DB) error
	FindByAdminIdAndKey(adminId int64, key string) ([]*model.AdminConfig, error)
	Save(configs []*model.AdminConfig) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.AdminConfig]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.AdminConfig](db)}
}
