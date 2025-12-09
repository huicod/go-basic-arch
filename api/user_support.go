package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// InsertUserSupport 点赞评论
// @Tags     UserSupportModule
// @Summary  点赞评论
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UserSupportRequest true "点赞信息"
// @Success  200  {object} dto.BaseResponse "点赞成功"
// @Router   /userSupport/insert [post]
func InsertUserSupport(c *gin.Context) {
	req := dto.UserSupportRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	cerr := service.InsertUserSupport(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "点赞成功", RequestID: c.GetString("request_id")})
}

// DeleteUserSupport 取消点赞
// @Tags     UserSupportModule
// @Summary  取消点赞评论
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UserSupportRequest true "取消点赞信息"
// @Success  200  {object} dto.BaseResponse "取消成功"
// @Router   /userSupport/delete [post]
func DeleteUserSupport(c *gin.Context) {
	req := dto.UserSupportRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	cerr := service.DeleteUserSupport(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "取消点赞成功", RequestID: c.GetString("request_id")})
}

// TestUserSupport 查询是否点赞
// @Tags     UserSupportModule
// @Summary  查询用户是否已点赞某评论
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UserSupportTestRequest true "查询信息"
// @Success  200  {object} dto.UserSupportTestResponse
// @Router   /userSupport/test [post]
func TestUserSupport(c *gin.Context) {
	req := dto.UserSupportTestRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	status, cerr := service.IsUserSupport(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.UserSupportTestResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "查询成功", RequestID: c.GetString("request_id")},
		Status:       status,
	})
}
