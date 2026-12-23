package pay_balance_log

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 余额日志仓储接口
type Interface interface {
	Create(data *model.PayBalanceLog, tx ...*gorm.DB) error
	Select(where *SelectBalanceLog, queryPage *page.Query) (*page.Result[*model.PayBalanceLog], error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.PayBalanceLog]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.PayBalanceLog](db)}
}
