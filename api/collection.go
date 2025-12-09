package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AddCollection 添加收藏
// @Tags     CollectionModule
// @Summary  添加收藏 (歌曲或歌单)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddCollectionRequest true "收藏信息"
// @Success  200  {object} dto.BaseResponse "收藏成功"
// @Router   /collection/add [post]
func AddCollection(c *gin.Context) {
	req := dto.AddCollectionRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId")) // 从 Token 获取
	cerr := service.AddCollection(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "收藏成功", RequestID: c.GetString("request_id")})
}

// DeleteCollection 取消收藏
// @Tags     CollectionModule
// @Summary  取消收藏
// @Security ApiKeyAuth
// @Param    type query int true "类型(0歌曲1歌单)"
// @Param    song_id query int false "歌曲ID"
// @Param    song_list_id query int false "歌单ID"
// @Success  200 {object} dto.BaseResponse
// @Router   /collection/delete [delete]
// 注意：前端可以使用 DELETE body 传参，也可以用 Query。这里兼容 Query 以便 Swagger 测试，或者根据你的习惯用 Body 也可以。
// 为了保持统一，demands 里面 DELETE 方法通常带参数，这里我用 Query Bind。
func DeleteCollection(c *gin.Context) {
	req := dto.DeleteCollectionRequest{}
	// ShouldBindQuery 支持从 URL 参数绑定
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	userId := uint(c.GetInt("userId"))

	cerr := service.DeleteCollection(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "取消收藏成功"})
}

// GetCollectionStatus 查询收藏状态
// @Tags     CollectionModule
// @Summary  查询是否已收藏
// @Security ApiKeyAuth
// @Param    type query int true "类型(0歌曲1歌单)"
// @Param    song_id query int false "歌曲ID"
// @Param    song_list_id query int false "歌单ID"
// @Success  200 {object} dto.CollectionStatusResponse
// @Router   /collection/status [get]
func GetCollectionStatus(c *gin.Context) {
	req := dto.CollectionStatusRequest{}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	userId := uint(c.GetInt("userId"))
	status, cerr := service.GetCollectionStatus(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.CollectionStatusResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Status:       status,
	})
}

// GetCollectionDetail 获取用户收藏列表
// @Tags     CollectionModule
// @Summary  获取用户的收藏列表
// @Param    user_id query int true "用户ID"
// @Param    type    query int true "类型(0歌曲1歌单)"
// @Param    page    query int false "页码"
// @Success  200 {object} dto.CollectionListResponse
// @Router   /collection/detail [get]
func GetCollectionDetail(c *gin.Context) {
	req := dto.GetCollectionListRequest{}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	// 默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, cerr := service.GetUserCollectionList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.CollectionListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}
