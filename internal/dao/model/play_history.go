package model

import (
	"time"
)

// PlayHistory 播放历史表
// 用途：用户个人的“最近播放”，以及社交功能的“好友在听”
type PlayHistory struct {
	Id         uint64 `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId     uint   `gorm:"not null;index:idx_user_id;comment:'用户id'"` // 核心索引：查某人的历史
	SongId     uint   `gorm:"not null;comment:'歌曲id'"`
	SongListId *uint  `gorm:"comment:'所属歌单id'"` // 可选：记录从哪个歌单点的播放

	// 基础字段
	CreateAt time.Time `gorm:"column:created_at;index:idx_created_at"` // 核心索引：按时间倒序展示
}

func (PlayHistory) GetTable() string {
	return "play_history"
}
