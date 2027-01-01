package log

import (
	"time"

	"server/app/model"
)

// DeleteBefore 按创建时间索引选取一批过期日志，在同一条 SQL 中删除。
func (r *Repository) DeleteBefore(before time.Time, limit int) (int64, error) {
	db := r.Database.Db
	ids := db.Model(&model.Log{}).Select("id").
		Where("create_time < ?", before.Format(time.DateTime)).
		Order("create_time ASC").Limit(limit)
	result := db.Where("id IN (?)", ids).Delete(&model.Log{})
	return result.RowsAffected, result.Error
}
