package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	ginutil "go-basic-arch/internal/pkg/ginutil"

	"github.com/gin-gonic/gin"
)

// RefreshToken 刷新 Access Token
// @Tags     UserModule
// @Summary  刷新 Access Token
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.RefreshTokenRequest true "刷新令牌"
// @Success  200  {object} dto.RefreshTokenResponse{AccessToken=string} "刷新成功"
// @Failure  400  {object} dto.RefreshTokenResponse "请求错误"
// @Failure  401  {object} dto.RefreshTokenResponse "刷新令牌无效或已过期"
// @Router   /user/refresh [post]
func RefreshToken(c *gin.Context) {
	req := dto.RefreshTokenRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	// --- 更新：接收 newAccessToken 和 newRefreshToken ---
	newAccessToken, newRefreshToken, cerr := service.RefreshToken(&req)
	if cerr != nil {
		// 如果令牌无效或过期，返回 401 Unauthorized
		if cerr.Code == coder.AUTH_REFRESH_TOKEN_INVALID || cerr.Code == coder.AUTH_REFRESH_TOKEN_EXPIRED || cerr.Code == coder.USER_NOT_FOUND || cerr.Code == coder.AUTH_ACCOUNT_DISABLED {
			c.JSON(http.StatusUnauthorized, dto.RefreshTokenResponse{
				BaseResponse: dto.BaseResponse{
					RequestID: c.GetString("request_id"),
					Code:      int(cerr.Code),
					Msg:       cerr.Msg,
				},
			})
			return
		}
		// 其他内部错误
		c.JSON(http.StatusInternalServerError, dto.RefreshTokenResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.RefreshTokenResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "令牌刷新成功",
		},
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken, // <-- (新增) 返回新的 Refresh Token
	})
}
