package model

import (
	"time"
)

// SongList 歌单表
type SongList struct {
	Id           uint    `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	Title        string  `gorm:"type:varchar(255);not null;comment:'标题'"`
	Pic          *string `gorm:"type:varchar(255);comment:'歌单图片'"` // 可空
	Introduction *string `gorm:"type:text;comment:'简介'"`           // 可空
	Style        *string `gorm:"type:varchar(10);default:'无';comment:'风格'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (SongList) GetTable() string {
	return "song_list"
}
