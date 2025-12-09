package model

import (
	"time"
)

// Banner 轮播图表
type Banner struct {
	Id  uint   `gorm:"primary_key;AUTO_INCREMENT;comment:'id'"`
	Pic string `gorm:"type:varchar(255);not null;comment:'图片地址'"`

	// 基础字段 (框架规范)
	CreateAt time.Time  `gorm:"column:created_at"`
	UpdateAt time.Time  `gorm:"column:updated_at"`
	DeleteAt *time.Time `gorm:"column:deleted_at"`
}

func (Banner) GetTable() string {
	return "banner"
}
