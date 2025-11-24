package dao

import (
	"time"

	// 修复：更改为本项目 logger
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	// DB 全局数据库实例
	DB *gorm.DB
)

// InitDB 初始化数据库
func InitDB(dsn string, maxIdle, maxOpen int, maxLife int) error {
	cfg := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	}

	db, err := gorm.Open(mysql.Open(dsn), cfg)
	if err != nil {
		// logger.Error("connect database failed", zap.Error(err))
		// 修复：使用中文日志以匹配 main.go
		logger.Error("数据库连接失败", zap.Error(err))
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		// logger.Error("get sql db failed", zap.Error(err))
		logger.Error("获取 sql db 实例失败", zap.Error(err))
		return err
	}

	if maxIdle > 0 {
		sqlDB.SetMaxIdleConns(maxIdle)
	}
	if maxOpen > 0 {
		sqlDB.SetMaxOpenConns(maxOpen)
	}
	if maxLife > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(maxLife) * time.Second)
	}

	DB = db
	// logger.Info("database initialized successfully",
	logger.Info("数据库初始化成功",
		zap.Int("max_idle", maxIdle),
		zap.Int("max_open", maxOpen),
		zap.Int("conn_max_lifetime_sec", maxLife))
	return nil
}

func SeedAdmin() {
	var count int64
	// 检查是否已有管理员
	if err := DB.Model(&model.Admin{}).Count(&count).Error; err != nil {
		logger.Error("检查管理员账号失败", zap.Error(err))
		return
	}

	if count == 0 {
		logger.Info("未检测到管理员账号，正在创建默认管理员...")

		// 默认密码: 123 (生产环境请务必修改)
		hashedPwd, err := hash.HashPassword("123")
		if err != nil {
			logger.Error("管理员密码加密失败", zap.Error(err))
			return
		}

		admin := model.Admin{
			Username: "admin",
			Password: hashedPwd,
			Role:     "superadmin",
			Status:   0,
			CreateAt: time.Now(),
			UpdateAt: time.Now(),
		}

		if err := DB.Create(&admin).Error; err != nil {
			logger.Error("创建默认管理员失败", zap.Error(err))
		} else {
			logger.Info("默认管理员创建成功: admin / 123")

			// 顺便给管理员加上 Casbin 角色 (虽然 service/admin.go 登录时也加了，这里双保险)
			_, _ = Enforcer.AddRoleForUser("admin-admin", "admin")
		}
	}
}
