package model

import (
	"time"
)

// Admin 管理员表
type Admin struct {
	Id       int        `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	Username string     `gorm:"unique;not null; comment:'管理员用户名'"`
	Password string     `gorm:"type:varchar(150);not null; comment:'密码'"`
	Role     string     `gorm:"type:varchar(50);comment:'角色'"` // e.g., superadmin
	Status   int        `gorm:"type:tinyint(1);default:0;comment:'状态，0：正常，1：禁用'"`
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Admin) GetTable() string {
	return "admin"
}
