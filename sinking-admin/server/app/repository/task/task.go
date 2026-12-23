package task

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 计划任务仓储接口
type Interface interface {
	Create(data *model.Task) error
	CreateDefaults(list []*model.Task) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindById(id int64) (*model.Task, error)
	SelectSchedules() ([]*model.Task, error)
	Select(where *SelectTask, queryPage *page.Query) (*page.Result[*Task], error)
	UpdateById(id int64, data *UpdateTask) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Task]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Task](db)}
}
