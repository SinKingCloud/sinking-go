package user_config

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"
)

// Interface 用户配置仓储接口
type Interface interface {
	FindByUserIdAndKey(userId int64, key string) ([]*model.UserConfig, error)
	Save(configs []*model.UserConfig) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.UserConfig]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.UserConfig](db)}
}
