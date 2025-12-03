package model

import (
	"time"
)

type Users struct {
	Id       uint       `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	Uuid     string     `gorm:"type:varchar(150);not null;unique_index:idx_uuid;comment:'uuid'"`
	Username string     `gorm:"unique;not null; comment:'用户名'"`
	Password string     `gorm:"type:varchar(150);not null; comment:'密码'"`
	Nickname string     `gorm:"comment:'昵称'"`
	Avatar   string     `gorm:"type:varchar(150);comment:'头像'"`
	Email    string     `gorm:"type:varchar(80);column:email;comment:'邮箱'"`
	Status   int        `gorm:"type:tinyint(1);default:0;comment:'用户状态，0：正常，1：禁用'"` // 状态含义根据需要调整
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Users) GetTable() string {
	return "users"
}
