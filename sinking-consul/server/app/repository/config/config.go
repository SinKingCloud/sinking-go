package config

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"
)

// Interface 配置仓储接口
type Interface interface {
	CountByStatus(status int) (total int64, err error)                                //根据status统计
	CountAll() (total int64, err error)                                               //统计全部
	FindByGroupAndName(group string, name string) (*model.Config, error)              //通过分组和名称查询配置信息
	Save(configs []*model.Config) error                                               //保存数据
	SelectAll() (list []*model.Config, err error)                                     //查询所有
	Select(where *SelectConfig, queryPage *page.Query) (*page.Result[*Config], error) //查询数据
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Config]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Config](db)}
}
