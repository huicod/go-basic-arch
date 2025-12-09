package model

import (
	"time"
)

// Collect 收藏表
// 逻辑说明：
// 1. 收藏歌单：插入一条记录，Type=1, SongListId=xxx, UserId=当前用户
// 2. 批量收藏单曲：Service层收到 []SongId，循环插入多条记录，每条 Type=0, SongId=xxx, UserId=当前用户
type Collect struct {
	Id         uint  `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId     uint  `gorm:"not null;comment:'用户id'"`
	Type       int   `gorm:"type:tinyint(4);not null;comment:'收藏类型:0歌曲1歌单'"`
	SongId     *uint `gorm:"comment:'歌曲id'"` // 指针：收藏歌单时此字段为NULL
	SongListId *uint `gorm:"comment:'歌单id'"` // 指针：收藏歌曲时此字段为NULL

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Collect) GetTable() string {
	return "collect"
}
