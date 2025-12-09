package model

import (
	"time"
)

// Song 歌曲表
type Song struct {
	Id           uint    `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	SingerId     uint    `gorm:"not null;comment:'歌手id'"`
	Name         string  `gorm:"type:varchar(45);not null;comment:'歌名'"`
	Introduction *string `gorm:"type:varchar(255);comment:'简介'"`   // 可空
	Pic          *string `gorm:"type:varchar(255);comment:'歌曲图片'"` // 可空
	Lyric        *string `gorm:"type:text;comment:'歌词'"`           // 可空
	Url          string  `gorm:"type:varchar(255);not null;comment:'歌曲地址'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at;comment:'发行时间'"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Song) GetTable() string {
	return "song"
}
