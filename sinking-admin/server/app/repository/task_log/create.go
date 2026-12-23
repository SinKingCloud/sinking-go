package task_log

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// Create 创建数据
func (r *Repository) Create(data *model.TaskLog) error {
	if data == nil {
		return nil
	}
	// 写入期间共享锁定任务行，删除先完成时跳过迟到的日志，消息重投时保留原记录。
	logTable := clause.Table{Name: data.TableName()}
	taskTable := clause.Table{Name: (&model.Task{}).TableName()}
	return r.Database.Db.Exec(`
		INSERT INTO ? (id, task_id, content, create_time)
		SELECT ?, id, ?, ? FROM ? WHERE id = ? FOR SHARE
		ON DUPLICATE KEY UPDATE id = ?.id`,
		logTable, data.Id, data.Content, data.CreateTime, taskTable, data.TaskId, logTable,
	).Error
}
