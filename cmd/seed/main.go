package main

import (
	"fmt"
	"math/rand"
	"time"

	"go-basic-arch/internal/dao/model"
	"go-basic-arch/pkg/hash"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema" // 👈 必须引入这个包
)

// DSN 配置
const dsn = "root:0220059cyCY@tcp(localhost:3307)/lionchat_base?charset=utf8mb4&parseTime=True&loc=Local"

func main() {
	// 1. 连接数据库 (关键修改在 Config 中)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
		// 👇👇👇 关键配置：强制使用单数表名 👇👇👇
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // Song -> song, SongStat -> song_stat
		},
	})
	if err != nil {
		panic("❌ 连接数据库失败: " + err.Error())
	}

	fmt.Println("🛠️  正在检查并创建数据库表结构...")

	// 自动迁移：GORM 会根据 NamingStrategy 自动去建 song 表而不是 songs 表
	err = db.AutoMigrate(
		&model.Users{},
		&model.Song{},
		&model.SongStat{},
	)
	if err != nil {
		panic("❌ 自动建表失败: " + err.Error())
	}
	fmt.Println("✅ 表结构检查完毕")

	fmt.Println("🚀 开始生成测试数据...")

	// 2. 生成用户
	generateUsers(db, 10000)

	// 3. 生成歌曲
	generateSongs(db, 1000)

	fmt.Println("✅ 所有数据生成完毕！")
}

func generateUsers(db *gorm.DB, count int) {
	fmt.Println("--- 阶段 1: 生成用户数据 ---")

	commonPwd, _ := hash.HashPassword("123456")

	// 固定测试账号
	fixedUser := model.Users{
		Uuid:     uuid.New().String(),
		Username: "k6_tester",
		Password: commonPwd,
		Nickname: "K6调试员",
		Email:    "k6@test.com",
		Status:   0,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}

	if err := db.Where(model.Users{Username: "k6_tester"}).FirstOrCreate(&fixedUser).Error; err != nil {
		fmt.Printf("⚠️ 固定账号提示: %v\n", err)
	}

	fmt.Printf("正在生成 %d 个用户 (user_0 到 user_%d)...\n", count, count-1)

	batchSize := 1000
	users := make([]model.Users, 0, batchSize)

	for i := 0; i < count; i++ {
		uid := uuid.New().String()
		user := model.Users{
			Uuid:     uid,
			Username: fmt.Sprintf("user_%d", i),
			Password: commonPwd,
			Nickname: fmt.Sprintf("User%d", i),
			Email:    fmt.Sprintf("user%d@example.com", i),
			Status:   0,
			CreateAt: time.Now(),
			UpdateAt: time.Now(),
		}
		users = append(users, user)

		if len(users) >= batchSize {
			if err := db.Create(&users).Error; err != nil {
				// ignore errors
			}
			users = make([]model.Users, 0, batchSize)
			fmt.Printf("  已插入 %d/%d 用户\n", i+1, count)
		}
	}
	if len(users) > 0 {
		db.Create(&users)
	}
}

func generateSongs(db *gorm.DB, count int) {
	fmt.Println("--- 阶段 2: 生成歌曲数据 ---")
	fmt.Printf("正在生成 %d 首歌曲...\n", count)

	batchStatSize := 500
	songStats := make([]model.SongStat, 0, batchStatSize)
	dummyUrl := "http://localhost:9922/static/dummy.mp3"
	dummyIntro := "自动生成的测试歌曲"

	for i := 0; i < count; i++ {
		// 1. 插入 Song (此时会正确写入 song 表)
		song := model.Song{
			SingerId:     uint(rand.Intn(50) + 1),
			Name:         fmt.Sprintf("Test Song %d", i),
			Url:          dummyUrl,
			Introduction: &dummyIntro,
			CreateAt:     time.Now(),
			UpdateAt:     time.Now(),
		}

		if err := db.Create(&song).Error; err != nil {
			continue
		}

		// 2. 插入 SongStat (此时会正确写入 song_stat 表)
		stat := model.SongStat{
			SongId:       song.Id,
			PlayCount:    uint64(rand.Intn(10000)),
			CollectCount: uint64(rand.Intn(500)),
			CommentCount: uint64(rand.Intn(100)),
			ShareCount:   uint64(rand.Intn(50)),
			CreateAt:     time.Now(),
			UpdateAt:     time.Now(),
		}
		songStats = append(songStats, stat)

		if len(songStats) >= batchStatSize {
			if err := db.Create(&songStats).Error; err != nil {
				fmt.Printf("❌ Stat插入失败: %v\n", err)
			}
			songStats = make([]model.SongStat, 0, batchStatSize)
			fmt.Printf("  已处理 %d/%d 首歌曲\n", i+1, count)
		}
	}
	if len(songStats) > 0 {
		db.Create(&songStats)
	}
}
