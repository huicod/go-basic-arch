package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	ginutil "go-basic-arch/internal/pkg/ginutil"

	"github.com/gin-gonic/gin"
)

// Register 用户注册
// @Tags     UserModule
// @Summary  用户注册
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.RegisterRequest true "注册信息"
// @Success  200  {object} dto.RegisterResponse "注册成功"
// @Failure  400  {object} dto.RegisterResponse "请求错误或注册失败"
// @Router   /user/register [post]
func Register(c *gin.Context) {
	req := dto.RegisterRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	cerr := service.Register(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.RegisterResponse{ // 业务失败返回200
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.RegisterResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS, // 假设 0 为成功码
			Msg:       "注册成功",
		},
	})
}
