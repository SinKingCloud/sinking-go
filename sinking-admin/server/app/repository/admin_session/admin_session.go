package admin_session

import (
	"server/app/model"
	repositoryUserSession "server/app/repository/user_session"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 管理员会话仓储接口
type Interface interface {
	Create(data *model.UserSession) error
	DeleteByToken(token string) error
	DeleteByUserId(userId int64, tx ...*gorm.DB) error
	DeleteByUserIdAndTokens(userId int64, tokens []string) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindByToken(token string) (*model.UserSession, error)
	SelectTokensByUserId(userId int64, tx ...*gorm.DB) ([]string, error)
	SelectExpireSessions(tx ...*gorm.DB) (map[int64]string, error)
	Select(where *repositoryUserSession.SelectSession, queryPage *page.Query) (*page.Result[*model.UserSession], error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.UserSession]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.UserSession](db)}
}
