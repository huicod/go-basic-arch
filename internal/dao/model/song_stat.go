package model

import (
	"time"
)

// SongStat 歌曲统计表
// 将高频更新的计数字段从 song 表分离，提升性能
type SongStat struct {
	SongId       uint   `gorm:"primary_key;comment:'歌曲id，与song表一对一'"` // 不自增，直接用 SongId 作为主键
	PlayCount    uint64 `gorm:"default:0;comment:'播放次数'"`
	CollectCount uint64 `gorm:"default:0;comment:'收藏次数'"`
	CommentCount uint64 `gorm:"default:0;comment:'评论次数'"`
	ShareCount   uint64 `gorm:"default:0;comment:'分享次数'"`

	// 基础字段
	CreateAt time.Time `gorm:"column:created_at"`
	UpdateAt time.Time `gorm:"column:updated_at"`
}

func (SongStat) GetTable() string {
	return "song_stat"
}
