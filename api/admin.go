package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	ginutil "go-basic-arch/internal/pkg/ginutil"

	"github.com/gin-gonic/gin"
)

// AdminLogin 管理员登录
// @Tags     AdminModule
// @Summary  管理员登录
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AdminLoginRequest true "管理员登录凭据"
// @Success  200  {object} dto.AdminLoginResponse{AccessToken=string,RefreshToken=string} "登录成功"  // <-- 已修正：增加了 RefreshToken=string
// @Failure  400  {object} dto.AdminLoginResponse "请求错误或登录失败"
// @Router   /admin/login [post]
func AdminLogin(c *gin.Context) {
	req := dto.AdminLoginRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	// 更新：接收三个返回值
	accessToken, refreshToken, cerr := service.AdminLogin(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.AdminLoginResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.AdminLoginResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "管理员登录成功",
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken, // <-- 新增
	})
}
