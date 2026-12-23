package admin_log

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 管理员操作日志仓储接口
type Interface interface {
	Create(data *model.AdminLog, tx ...*gorm.DB) error
	DeleteByUserId(userId int64, tx ...*gorm.DB) error
	Select(where *SelectAdminLog, queryPage *page.Query) (*page.Result[*model.AdminLog], error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.AdminLog]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.AdminLog](db)}
}
