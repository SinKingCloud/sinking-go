package task_log

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 任务日志仓储接口
type Interface interface {
	Create(data *model.TaskLog) error
	DeleteByTaskIds(taskIds []int64, tx ...*gorm.DB) error
	Select(where *SelectLog, queryPage *page.Query) (*page.Result[*model.TaskLog], error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.TaskLog]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.TaskLog](db)}
}
