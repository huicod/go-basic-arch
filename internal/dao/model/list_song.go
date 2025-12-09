package model

import (
	"time"
)

// ListSong 歌单包含歌曲列表
type ListSong struct {
	Id         uint `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	SongId     uint `gorm:"not null;comment:'歌曲id'"`
	SongListId uint `gorm:"not null;comment:'歌单id'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (ListSong) GetTable() string {
	return "list_song"
}
