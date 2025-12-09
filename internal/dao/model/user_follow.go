package model

import (
	"time"
)

// UserFollow 关注表
// 场景1：关注用户 -> Type=0, FollowId=目标用户ID
// 场景2：关注歌手 -> Type=1, FollowId=目标歌手ID
type UserFollow struct {
	Id       uint `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId   uint `gorm:"not null;index:idx_user_follow;comment:'发起关注的用户id'"`
	FollowId uint `gorm:"not null;index:idx_user_follow;comment:'被关注的对象id'"`
	Type     int  `gorm:"type:tinyint(1);default:0;comment:'关注类型：0用户，1歌手'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (UserFollow) GetTable() string {
	return "user_follow"
}
