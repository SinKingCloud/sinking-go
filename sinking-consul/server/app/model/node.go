package model

import (
	"database/sql/driver"
	"time"

	"server/app/util/str"

	"gorm.io/gorm"
)

// NodeTime 集群同步和分页游标保留微秒，页面仍按秒显示。
type NodeTime struct{ str.DateTime }

func (t NodeTime) Value() (driver.Value, error) {
	return time.Time(t.DateTime).Format("2006-01-02 15:04:05.999999"), nil
}

// Node 服务列表
type Node struct {
	Group        string       `gorm:"column:group" json:"group"`
	Name         string       `gorm:"column:name" json:"name"`
	Address      string       `gorm:"column:address" json:"address"`
	OnlineStatus int          `gorm:"column:online_status" json:"online_status"`
	Status       int          `gorm:"column:status" json:"status"`
	LastHeart    int64        `gorm:"column:last_heart" json:"last_heart"`
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime   NodeTime     `gorm:"column:update_time" json:"update_time"`
}

// TableName 获取表名
func (*Node) TableName() string {
	return "cloud_nodes"
}

// BeforeCreate 创建前
func (t *Node) BeforeCreate(_ *gorm.DB) error {
	if time.Time(t.CreateTime).IsZero() {
		t.CreateTime = str.DateTime(time.Now())
	}
	return nil
}
