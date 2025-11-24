package service

import (
	"errors"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/logger"
	"go-basic-arch/pkg/token"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AdminLogin
func AdminLogin(req *dto.AdminLoginRequest) (string, string, *cerror.CodeError) {
	adminUser := model.Admin{}
	err := dao.DB.Table(adminUser.GetTable()).Where("username = ?", req.Username).First(&adminUser).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", cerror.NewCodeError(coder.AUTH_ACCOUNT_NOT_EXIST, "管理员账户不存在")
	}
	if err != nil {
		return "", "", cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if !hash.VerifyPassword(adminUser.Password, req.Password) {
		return "", "", cerror.NewCodeError(coder.AUTH_PASSWORD_INCORRECT, coder.GetErrorMessage(coder.AUTH_PASSWORD_INCORRECT))
	}

	if adminUser.Status != 0 {
		return "", "", cerror.NewCodeError(coder.AUTH_ACCOUNT_DISABLED, "管理员账户已被禁用")
	}

	// 构造 Admin 的 Token 载荷
	adminUUID := "admin-" + adminUser.Username
	tempUserForToken := &model.Users{
		Id:       adminUser.Id,
		Uuid:     adminUUID, // 确保 Admin 的 UUID 唯一且可识别
		Username: adminUser.Username,
	}

	// <-- 新增：为管理员分配 'admin' 角色 (幂等操作)
	role := "admin"
	added, err := dao.Enforcer.AddRoleForUser(adminUUID, role)
	if err != nil {
		// 分配角色失败不应阻止登录，但必须记录日志
		logger.Error("为管理员分配角色失败", zap.Error(err), zap.String("uuid", adminUUID), zap.String("role", role))
	}
	if added {
		logger.Info("Casbin 角色分配成功", zap.String("uuid", adminUUID), zap.String("role", role))
		dao.Enforcer.SavePolicy() // 保存更改
	}
	// --> 结束新增

	// 生成 Access Token
	accessToken, err := token.GenerateAccessToken(tempUserForToken)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, err.Error())
	}

	// 生成 Refresh Token
	refreshToken, err := token.GenerateRefreshToken(tempUserForToken)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, "生成刷新令牌失败: "+err.Error())
	}

	return accessToken, refreshToken, nil
}
