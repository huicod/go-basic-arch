package model

import (
	"time"
)

// Singer 歌手表
type Singer struct {
	Id           uint      `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	Name         string    `gorm:"type:varchar(45);not null;comment:'歌手名字'"`
	Sex          int       `gorm:"type:tinyint(1);default:0;comment:'性别（0女1男2组合3不明）'"`
	Pic          string    `gorm:"type:varchar(255);comment:'歌手头像'"`
	Birth        time.Time `gorm:"type:datetime;comment:'生日'"`
	Location     string    `gorm:"type:varchar(45);comment:'地区'"`
	Introduction string    `gorm:"type:varchar(255);comment:'简介'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

// GetTable 返回表名
func (Singer) GetTable() string {
	return "singer"
}
