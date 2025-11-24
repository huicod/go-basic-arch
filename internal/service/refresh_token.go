package service

import (
	"errors"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/token"

	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

// RefreshToken 验证 Refresh Token 并颁发新的 Access Token 和 Refresh Token
// --- 更新：返回 (string, string, *cerror.CodeError) ---
func RefreshToken(req *dto.RefreshTokenRequest) (string, string, *cerror.CodeError) {
	// 1. 解析 Refresh Token
	claims, err := token.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		var code int32
		var msg string

		// 检查是否为JWT验证错误
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&(jwt.ValidationErrorExpired) != 0 {
				code = coder.AUTH_REFRESH_TOKEN_EXPIRED
				msg = coder.GetErrorMessage(coder.AUTH_REFRESH_TOKEN_EXPIRED)
			} else {
				code = coder.AUTH_REFRESH_TOKEN_INVALID
				msg = coder.GetErrorMessage(coder.AUTH_REFRESH_TOKEN_INVALID)
			}
		} else {
			code = coder.AUTH_REFRESH_TOKEN_INVALID
			msg = err.Error()
		}
		return "", "", cerror.NewCodeError(code, msg)
	}

	// 2. 检查 UserUUID 是否存在
	if claims.UserUUID == "" {
		return "", "", cerror.NewCodeError(coder.AUTH_REFRESH_TOKEN_INVALID, "令牌中缺少用户信息")
	}

	// 3. 从数据库中查找用户，确保用户仍然有效
	currentUser := model.Users{}
	dbErr := dao.DB.Table(currentUser.GetTable()).Where("uuid = ?", claims.UserUUID).First(&currentUser).Error

	if errors.Is(dbErr, gorm.ErrRecordNotFound) {
		// 即使用户在令牌签发时有效，但现在已被删除
		return "", "", cerror.NewCodeError(coder.USER_NOT_FOUND, coder.GetErrorMessage(coder.USER_NOT_FOUND))
	}
	if dbErr != nil {
		return "", "", cerror.NewCodeError(coder.DB_QUERY_FAILED, dbErr.Error())
	}

	// 4. 检查用户状态
	if currentUser.Status != 0 {
		return "", "", cerror.NewCodeError(coder.AUTH_ACCOUNT_DISABLED, coder.GetErrorMessage(coder.AUTH_ACCOUNT_DISABLED))
	}

	// 5. 颁发新的 Access Token
	newAccessToken, err := token.GenerateAccessToken(&currentUser)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, err.Error())
	}

	// --- 6. (新增) 颁发新的 Refresh Token (轮换) ---
	newRefreshToken, err := token.GenerateRefreshToken(&currentUser)
	if err != nil {
		return "", "", cerror.NewCodeError(coder.AUTH_TOKEN_GENERATE_FAILED, "生成刷新令牌失败: "+err.Error())
	}

	return newAccessToken, newRefreshToken, nil
}
