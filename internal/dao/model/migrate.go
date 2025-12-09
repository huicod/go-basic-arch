package model

import (
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// 迁移 Users 和 Admin 表
	db.AutoMigrate(&Users{}, &Admin{}, &Singer{}, &Song{}, &SongStat{}, &SongList{}, &ListSong{}, &Collect{}, &UserFollow{}, &UserSupport{}, &Comment{}, &PlayHistory{})
}
