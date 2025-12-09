package model

import (
	"time"
)

// Notification 站内通知表
type Notification struct {
	Id        uint64  `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	UserId    uint    `gorm:"not null;index:idx_user_id;comment:'接收通知的用户id'"`
	Title     string  `gorm:"type:varchar(100);not null;comment:'通知标题'"`
	Content   *string `gorm:"type:varchar(500);comment:'通知内容'"` // 可空，有些只有标题
	Type      int     `gorm:"type:tinyint(1);default:0;comment:'类型:0系统,1新歌推送,2点赞互动'"`
	RelatedId *uint   `gorm:"comment:'关联id(如新歌id,评论id)，方便跳转'"`
	IsRead    int     `gorm:"type:tinyint(1);default:0;comment:'是否已读:0未读,1已读'"`

	// 基础字段
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Notification) GetTable() string {
	return "notification"
}
