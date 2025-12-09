package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AddComment 提交评论
// @Tags     CommentModule
// @Summary  提交评论 (支持二级回复)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddCommentRequest true "评论内容"
// @Success  200  {object} dto.BaseResponse "评论成功"
// @Router   /comment/add [post]
func AddComment(c *gin.Context) {
	req := dto.AddCommentRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	userId := uint(c.GetInt("userId"))
	cerr := service.AddComment(userId, &req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "评论成功", RequestID: c.GetString("request_id")})
}

// DeleteComment 删除评论
// @Tags     CommentModule
// @Summary  删除评论
// @Security ApiKeyAuth
// @Param    id query int true "评论ID"
// @Success  200 {object} dto.BaseResponse
// @Router   /comment/delete [delete]
func DeleteComment(c *gin.Context) {
	// 使用 Query 绑定
	idStr := c.Query("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "无效的评论ID"})
		return
	}

	userId := uint(c.GetInt("userId"))
	role := c.GetString("role")

	cerr := service.DeleteComment(userId, role, uint(id))
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "删除成功"})
}

// LikeComment 评论点赞
// @Tags     CommentModule
// @Summary  评论点赞
// @Security ApiKeyAuth
// @Param    data body dto.LikeCommentRequest true "评论ID"
// @Success  200  {object} dto.BaseResponse "点赞成功"
// @Router   /comment/like [post]
func LikeComment(c *gin.Context) {
	req := dto.LikeCommentRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.LikeComment(req.ID)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "点赞成功"})
}

// GetSongComments 获取歌曲评论列表 (树状)
// @Tags     CommentModule
// @Summary  获取歌曲评论列表
// @Param    songId   query int true "歌曲ID"
// @Param    page     query int false "页码"
// @Param    pageSize query int false "每页条数"
// @Success  200 {object} dto.CommentListResponse
// @Router   /comment/song/detail [get]
func GetSongComments(c *gin.Context) {
	getComments(c, 0)
}

// GetSongListComments 获取歌单评论列表 (树状)
// @Tags     CommentModule
// @Summary  获取歌单评论列表
// @Param    songListId query int true "歌单ID"
// @Param    page       query int false "页码"
// @Param    pageSize   query int false "每页条数"
// @Success  200 {object} dto.CommentListResponse
// @Router   /comment/songList/detail [get]
func GetSongListComments(c *gin.Context) {
	getComments(c, 1)
}

// getComments 内部通用处理函数
func getComments(c *gin.Context, typeVal int) {
	req := dto.CommentListRequest{}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	// 补充校验
	if typeVal == 0 && req.SongId == nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "songId必填"})
		return
	}
	if typeVal == 1 && req.SongListId == nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "songListId必填"})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 尝试获取当前用户ID (未登录也可以看评论，所以非强制)
	// 如果 JwtMiddleware 没有强制拦截，这里可能是 0
	userId := uint(c.GetInt("userId"))

	list, total, cerr := service.GetCommentList(&req, userId)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.CommentListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}
