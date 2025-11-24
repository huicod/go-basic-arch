package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Login 用户登录
// @Tags     UserModule
// @Summary  用户登录
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.LoginRequest true "登录凭据"
// @Success  200  {object} dto.LoginResponse{AccessToken=string,RefreshToken=string} "登录成功"
// @Failure  400  {object} dto.LoginResponse "请求错误或登录失败"
// @Router   /user/login [post]
func Login(c *gin.Context) {
	req := dto.LoginRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	accessToken, refreshToken, cerr := service.Login(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.LoginResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "登录成功",
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
