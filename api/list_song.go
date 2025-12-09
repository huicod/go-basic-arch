package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AddListSong 给歌单添加歌曲
// @Tags     ListSongModule
// @Summary  给歌单添加歌曲 (管理员)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddListSongRequest true "关联信息"
// @Success  200  {object} dto.BaseResponse "添加成功"
// @Router   /listSong/add [post]
func AddListSong(c *gin.Context) {
	req := dto.AddListSongRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.AddSongToList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "添加成功", RequestID: c.GetString("request_id")})
}

// DeleteListSong 删除歌单里的歌曲
// @Tags     ListSongModule
// @Summary  删除歌单里的歌曲 (管理员)
// @Security ApiKeyAuth
// @Param    songId query int true "歌曲ID"
// @Param    songListId query int true "歌单ID"
// @Success  200 {object} dto.BaseResponse
// @Router   /listSong/delete [delete] // 这里注意：GET/DELETE请求通常用query参数，但也可用body，这里用query兼容demands
func DeleteListSong(c *gin.Context) {
	// 获取 Query 参数
	songIdStr := c.Query("songId")
	listIdStr := c.Query("songListId")

	songId, err1 := strconv.Atoi(songIdStr)
	listId, err2 := strconv.Atoi(listIdStr)

	if err1 != nil || err2 != nil || songId <= 0 || listId <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "参数错误: songId和songListId必填且为正整数"})
		return
	}

	req := dto.DeleteListSongRequest{
		SongId:     uint(songId),
		SongListId: uint(listId),
	}

	cerr := service.DeleteSongFromList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "删除成功"})
}

// GetListSongDetail 获取歌单内的歌曲列表
// @Tags     ListSongModule
// @Summary  获取指定歌单ID的歌曲列表
// @Param    songListId query int true "歌单ID"
// @Param    page query int false "页码"
// @Param    pageSize query int false "每页数量"
// @Success  200 {object} dto.ListSongDetailResponse
// @Router   /listSong/detail [get]
func GetListSongDetail(c *gin.Context) {
	var req dto.ListSongDetailRequest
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

	list, total, cerr := service.GetListSongDetail(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.ListSongDetailResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}
