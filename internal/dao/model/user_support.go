package model

import (
	"time"
)

// UserSupport 用户点赞/支持表
type UserSupport struct {
	Id        uint   `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	CommentId uint   `gorm:"not null;comment:'评论id'"`
	UserId    string `gorm:"type:varchar(45);not null;comment:'用户id'"` // 原SQL定义为varchar

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (UserSupport) GetTable() string {
	return "user_support"
}
