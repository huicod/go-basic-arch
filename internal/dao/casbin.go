package dao

import (
	"go-basic-arch/pkg/logger"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	// Enforcer 全局 Casbin Enforcer
	Enforcer *casbin.Enforcer
)

// InitCasbin 初始化 Casbin Enforcer
func InitCasbin(db *gorm.DB) error {
	// 1. 初始化 GORM 适配器
	// 注意：NewAdapterByDB 会自动创建 'casbin_rule' 表（如果不存在）
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		logger.Error("Casbin GORM 适配器初始化失败", zap.Error(err))
		return err
	}

	// 2. 从 .conf 文件加载模型
	modelPath := "config/rbac_model.conf"
	enforcer, err := casbin.NewEnforcer(modelPath, adapter)
	if err != nil {
		logger.Error("Casbin Enforcer 初始化失败", zap.Error(err), zap.String("model_path", modelPath))
		return err
	}

	// 3. 从数据库加载策略
	if err := enforcer.LoadPolicy(); err != nil {
		logger.Error("Casbin 加载策略失败", zap.Error(err))
		return err
	}

	Enforcer = enforcer
	logger.Info("Casbin Enforcer 初始化成功")
	return nil
}

// SeedPolicies 播种基础权限策略
// 确保此操作是幂等的（多次运行不会重复添加）
func SeedPolicies() {
	if Enforcer == nil {
		logger.Error("Casbin Enforcer 未初始化，无法播种策略")
		return
	}

	policies := [][]string{
		// 角色: admin (管理员)
		// 策略: 允许 admin 访问所有 /v1/api/admin/ 路径
		{"admin", "/v1/api/admin/*", "*"},
		// 策略: 允许 admin 访问所有 /v1/api/profile/ 路径 (例如查看/更新 *任何* 用户)
		{"admin", "/v1/api/profile/*", "*"},

		// 角色: user (普通用户)
		// 策略: 允许 user 访问 /v1/api/profile/info 路径 (获取 *自己* 的信息)
		{"user", "/v1/api/profile/info", "GET"},
		// 策略: 允许 user 访问 /v1/api/profile/update 路径 (更新 *自己* 的信息)
		{"user", "/v1/api/profile/update", "POST"},
		// 策略: 允许 user 访问 /v1/api/user/refresh 路径 (刷新 *自己* 的Token)
		{"user", "/v1/api/user/refresh", "POST"},
	}

	// 批量添加策略 (AddPolicies 是幂等的，如果策略已存在则不会重复添加)
	added, err := Enforcer.AddPolicies(policies)
	if err != nil {
		logger.Error("Casbin 播种策略失败", zap.Error(err))
		return
	}

	if added {
		logger.Info("Casbin 策略播种成功")
		Enforcer.SavePolicy() // 保存到数据库
	} else {
		logger.Info("Casbin 策略已存在，无需播种")
	}
}
