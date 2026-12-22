package config

import (
	"database/sql/driver"
	"time"

	"server/app/util/str"
)

// updateTime 配置游标保留微秒，页面仍按秒显示。
type updateTime struct{ str.DateTime }

func (t updateTime) Value() (driver.Value, error) {
	return time.Time(t.DateTime).Format("2006-01-02 15:04:05.999999"), nil
}

type UpdateConfig struct {
	Type    *string
	Content *string
	Status  *int
}

type SelectConfig struct {
	Keyword         *string
	Group           *string
	Name            *string
	Type            *string
	Hash            *string
	Content         *string
	Status          *int
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

type Config struct {
	Group      string       `gorm:"column:group" json:"group"`
	Name       string       `gorm:"column:name" json:"name"`
	Type       string       `gorm:"column:type" json:"type"`
	Hash       string       `gorm:"column:hash" json:"hash"`
	Status     int          `gorm:"column:status" json:"status"`
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime updateTime   `gorm:"column:update_time" json:"update_time"`
}
