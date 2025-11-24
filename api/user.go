package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetUserInfo 获取当前用户信息
// @Tags     ProfileModule
// @Summary  获取当前用户信息
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} dto.GetUserInfoResponse{UserInfo=dto.UserInfo} "获取成功"
// @Failure  401  {object} dto.GetUserInfoResponse "Token无效"
// @Failure  500  {object} dto.GetUserInfoResponse "内部错误"
// @Router   /profile/info [get]
func GetUserInfo(c *gin.Context) {
	uuid := c.GetString("userUuid")
	reqID := c.GetString("request_id")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.GetUserInfoResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: reqID,
				Code:      coder.AUTH_TOKEN_INVALID,
				Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
			},
		})
		return
	}

	userInfo, cerr := service.GetUserInfor(uuid)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.GetUserInfoResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: reqID,
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.GetUserInfoResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "获取用户信息成功",
		},
		UserInfo: *userInfo,
	})
}

// UpdateUserInfo 更新当前用户信息
// @Tags     ProfileModule
// @Summary  更新当前用户信息
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdateUserReq true "要更新的用户信息"
// @Success  200  {object} dto.UpdateUserResponse "更新成功"
// @Failure  400  {object} dto.UpdateUserResponse "请求参数错误"
// @Failure  401  {object} dto.UpdateUserResponse "Token无效"
// @Failure  500  {object} dto.UpdateUserResponse "内部错误"
// @Router   /profile/update [post]
func UpdateUserInfo(c *gin.Context) {
	uuid := c.GetString("userUuid")
	if uuid == "" {
		c.JSON(http.StatusUnauthorized, dto.UpdateUserResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      coder.AUTH_TOKEN_INVALID,
				Msg:       coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID),
			},
		})
		return
	}

	req := dto.UpdateUserReq{}
	if ginutil.BindAndValidate(c, &req) {
		return // 错误已由 BindAndValidate 自动返回
	}

	cerr := service.UpdateUserInfor(uuid, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.UpdateUserResponse{
			BaseResponse: dto.BaseResponse{
				RequestID: c.GetString("request_id"),
				Code:      int(cerr.Code),
				Msg:       cerr.Msg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, dto.UpdateUserResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "用户信息更新成功",
		},
	})
}
