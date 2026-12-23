package config

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"
)

// Interface 系统配置仓储接口
type Interface interface {
	FindByGroup(group string) ([]*model.Config, error)
	Save(configs []*model.Config) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.Config]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.Config](db)}
}
