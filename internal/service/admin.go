package service

import (
	"errors"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/hash"
	"go-basic-arch/pkg/token"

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

	// 构造 Admin 的 UUID (为了与普通用户区分，可以保持之前的约定)
	adminUUID := "admin-" + adminUser.Username

	// [已删除] Casbin 角色分配代码

	// 生成 Access Token (使用 Admin 表中的 Role)
	accessToken, err := token.GenerateAccessToken(adminUser.Id, adminUUID, adminUser.Username, adminUser.Role)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, err.Error())
	}

	// 生成 Refresh Token
	refreshToken, err := token.GenerateRefreshToken(adminUUID, adminUser.Role)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, "生成刷新令牌失败: "+err.Error())
	}

	return accessToken, refreshToken, nil
}
