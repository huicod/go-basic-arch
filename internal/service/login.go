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

// Login 返回 AccessToken, RefreshToken, *cerror.CodeError
func Login(req *dto.LoginRequest) (string, string, *cerror.CodeError) {
	currentUser := model.Users{}
	err := dao.DB.Table(currentUser.GetTable()).Where("email = ? or username = ?", req.Account, req.Account).First(&currentUser).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", cerror.NewCodeError(coder.AUTH_ACCOUNT_NOT_EXIST, coder.GetErrorMessage(coder.AUTH_ACCOUNT_NOT_EXIST))
	}
	if err != nil {
		return "", "", cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	// 验证密码
	if !hash.VerifyPassword(currentUser.Password, req.Password) {
		return "", "", cerror.NewCodeError(coder.AUTH_PASSWORD_INCORRECT, coder.GetErrorMessage(coder.AUTH_PASSWORD_INCORRECT))
	}

	// 验证状态
	if currentUser.Status != 0 {
		return "", "", cerror.NewCodeError(coder.AUTH_ACCOUNT_DISABLED, coder.GetErrorMessage(coder.AUTH_ACCOUNT_DISABLED))
	}

	// 生成 Access Token (指定角色为 "user")
	accessToken, err := token.GenerateAccessToken(int(currentUser.Id), currentUser.Uuid, currentUser.Username, "user")
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, err.Error())
	}

	// 生成 Refresh Token (指定角色为 "user")
	refreshToken, err := token.GenerateRefreshToken(currentUser.Uuid, "user")
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, "生成刷新令牌失败: "+err.Error())
	}

	return accessToken, refreshToken, nil
}
