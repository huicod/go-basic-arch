package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AddFollow 关注
// @Tags     SocialModule
// @Summary  关注用户或歌手
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.FollowRequest true "关注信息"
// @Success  200  {object} dto.BaseResponse "关注成功"
// @Router   /follow/add [post]
func AddFollow(c *gin.Context) {
	req := dto.FollowRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	cerr := service.AddFollow(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "关注成功", RequestID: c.GetString("request_id")})
}

// DeleteFollow 取消关注
// @Tags     SocialModule
// @Summary  取消关注
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.FollowRequest true "取消关注信息"
// @Success  200  {object} dto.BaseResponse "取消成功"
// @Router   /follow/delete [post]
func DeleteFollow(c *gin.Context) {
	req := dto.FollowRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	cerr := service.UnFollow(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "取消关注成功", RequestID: c.GetString("request_id")})
}

// GetFollowStatus 查询关注状态
// @Tags     SocialModule
// @Summary  查询关注状态
// @Security ApiKeyAuth
// @Param    id   query int true "目标ID"
// @Param    type query int true "类型(0用户/1歌手)"
// @Success  200  {object} dto.FollowStatusResponse
// @Router   /follow/status [get]
func GetFollowStatus(c *gin.Context) {
	req := dto.FollowRequest{}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			Code:      coder.INVALID_PARAMETER,
			Msg:       "参数错误: " + err.Error(),
			RequestID: c.GetString("request_id"),
		})
		return
	}

	userId := uint(c.GetInt("userId"))
	status, cerr := service.GetFollowStatus(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.FollowStatusResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "查询成功", RequestID: c.GetString("request_id")},
		Status:       status,
	})
}

// GetMyFollows 获取我的关注列表
// @Tags     SocialModule
// @Summary  获取我的关注列表
// @Security ApiKeyAuth
// @Param    page     query int false "页码"
// @Param    pageSize query int false "每页数量"
// @Param    type     query int false "筛选类型(0用户/1歌手)"
// @Success  200      {object} dto.FollowListResponse
// @Router   /follow/list [get]
func GetMyFollows(c *gin.Context) {
	var req dto.FollowListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	userId := uint(c.GetInt("userId"))
	list, total, cerr := service.GetFollowList(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.FollowListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}

// GetMyFans 获取我的粉丝列表
// @Tags     SocialModule
// @Summary  获取我的粉丝列表
// @Security ApiKeyAuth
// @Param    page     query int false "页码"
// @Param    pageSize query int false "每页数量"
// @Success  200      {object} dto.FollowListResponse
// @Router   /follow/fans [get]
func GetMyFans(c *gin.Context) {
	var req dto.FollowListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	userId := uint(c.GetInt("userId"))
	list, total, cerr := service.GetFansList(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.FollowListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}
