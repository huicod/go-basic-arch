package model

import (
	"time"
)

// Comment 评论表
type Comment struct {
	Id         uint  `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId     uint  `gorm:"not null;comment:'用户id'"`
	SongId     *uint `gorm:"comment:'歌曲id'"` // 可空，因为可能是给歌单评论
	SongListId *uint `gorm:"comment:'歌单id'"` // 可空，因为可能是给歌曲评论

	// 新增：支持二级评论
	ParentId    *uint `gorm:"comment:'父评论id，为空则为一级评论'"`       // 指针类型，允许为 NULL
	ReplyUserId *uint `gorm:"comment:'被回复的用户id，用于二级评论展示@某人'"` // 指针类型，允许为 NULL

	Content *string `gorm:"type:varchar(255);comment:'评论内容'"`
	Type    int     `gorm:"type:tinyint(4);not null;comment:'评论类型:0歌曲1歌单'"`
	Up      int     `gorm:"type:int(10);default:0;comment:'点赞数'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Comment) GetTable() string {
	return "comment"
}
