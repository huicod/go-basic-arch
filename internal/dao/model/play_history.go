package model

import (
	"time"
)

// PlayHistory 播放历史表
// 核心设计：UserId + SongId 为联合唯一索引，用于记录"最后一次播放时间"
type PlayHistory struct {
	Id       uint64    `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId   uint      `gorm:"not null;uniqueIndex:idx_user_song;comment:'用户id'"` // 联合唯一
	SongId   uint      `gorm:"not null;uniqueIndex:idx_user_song;comment:'歌曲id'"` // 联合唯一
	PlayTime time.Time `gorm:"index;comment:'最后播放时间'"`                            // 普通索引，用于按时间排序
	Count    int       `gorm:"default:1;comment:'累计播放次数'"`                        // 扩展字段：统计听了多少次

	// 基础字段 (CreateAt 用于记录第一次听的时间, UpdateAt 记录最后一次)
	CreateAt time.Time `gorm:"column:created_at"`
	UpdateAt time.Time `gorm:"column:updated_at"`
}

func (PlayHistory) GetTable() string {
	return "play_history"
}
