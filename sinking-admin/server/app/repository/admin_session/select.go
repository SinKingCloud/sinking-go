package admin_session

import (
	"server/app/model"
	repositoryUserSession "server/app/repository/user_session"
	"server/app/util/page"
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// Select 查询会话列表
func (r *Repository) Select(where *repositoryUserSession.SelectSession, queryPage *page.Query) (*page.Result[*model.UserSession], error) {
	query := r.Database.Db.Model(&model.AdminSession{})
	query = where.Query(query)
	return r.Repository.SelectPage(query, queryPage, "token")
}

// SelectTokensByUserId 查询管理员所有会话的token
func (r *Repository) SelectTokensByUserId(userId int64, tx ...*gorm.DB) ([]string, error) {
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	var tokens []string
	err := db.Model(&model.AdminSession{}).
		Where("user_id = ?", userId).
		Pluck("token", &tokens).Error
	return tokens, err
}

// SelectExpireSessions 查询过期会话
func (r *Repository) SelectExpireSessions(tx ...*gorm.DB) (map[int64]string, error) {
	var list []struct {
		Id    int64  `gorm:"column:id"`
		Token string `gorm:"column:token"`
	}
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	err := db.
		Model(&model.AdminSession{}).
		Select("id, token").
		Where("expire_time < ?", str.DateTime(time.Now())).
		Find(&list).Error
	if err != nil {
		return nil, err
	}

	result := make(map[int64]string, len(list))
	for _, item := range list {
		if item.Id <= 0 {
			continue
		}
		result[item.Id] = item.Token
	}
	return result, nil
}
