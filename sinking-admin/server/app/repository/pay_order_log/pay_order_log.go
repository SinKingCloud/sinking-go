package pay_order_log

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 订单日志仓储接口
type Interface interface {
	Create(data *model.PayOrderLog, tx ...*gorm.DB) error
	DeleteByOrderIds(orderIds []int64, tx ...*gorm.DB) error
	FindById(id int64) (*model.PayOrderLog, error)
	Select(where *SelectOrderLog, queryPage *page.Query) (*page.Result[*OrderLog], error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*OrderLog]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*OrderLog](db)}
}
