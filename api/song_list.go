package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/fileutil"
	"go-basic-arch/pkg/logger"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AddSongList 添加歌单
// @Tags     SongListModule
// @Summary  添加歌单 (管理员)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.AddSongListRequest true "歌单信息"
// @Success  200  {object} dto.BaseResponse "添加成功"
// @Router   /songList/add [post]
func AddSongList(c *gin.Context) {
	req := dto.AddSongListRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.AddSongList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg, RequestID: c.GetString("request_id")})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "添加成功", RequestID: c.GetString("request_id")})
}

// DeleteSongList 删除歌单
// @Tags     SongListModule
// @Summary  删除歌单 (管理员)
// @Security ApiKeyAuth
// @Param    id query int true "歌单ID"
// @Success  200 {object} dto.BaseResponse
// @Router   /songList/delete [delete]
func DeleteSongList(c *gin.Context) {
	idStr := c.Query("id")
	id, _ := strconv.Atoi(idStr)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "无效ID"})
		return
	}

	cerr := service.DeleteSongList(uint(id))
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "删除成功"})
}

// GetSongLists 获取所有歌单(注意和GetSongList区分) (支持分页)
// @Tags     SongListModule
// @Summary  获取所有歌单
// @Param    page     query int false "页码"
// @Param    pageSize query int false "每页数量"
// @Success  200 {object} dto.SongSheetListResponse
// @Router   /songList [get]
func GetSongLists(c *gin.Context) {
	querySongLists(c, dto.GetSongListRequest{})
}

// GetSongListByTitle 根据标题模糊查询
// @Tags     SongListModule
// @Summary  根据歌单标题模糊查询
// @Param    title query string true "标题关键字"
// @Success  200 {object} dto.SongSheetListResponse
// @Router   /songList/likeTitle/detail [get]
func GetSongListByTitle(c *gin.Context) {
	title := c.Query("title")
	querySongLists(c, dto.GetSongListRequest{Title: title})
}

// GetSongListByStyle 根据风格模糊查询
// @Tags     SongListModule
// @Summary  根据歌单风格模糊查询
// @Param    style query string true "风格关键字"
// @Success  200 {object} dto.SongSheetListResponse
// @Router   /songList/style/detail [get]
func GetSongListByStyle(c *gin.Context) {
	style := c.Query("style")
	querySongLists(c, dto.GetSongListRequest{Style: style})
}

// querySongLists 内部辅助函数：处理查询逻辑
func querySongLists(c *gin.Context, preFill dto.GetSongListRequest) {
	var req dto.GetSongListRequest
	// 绑定 Query 参数 (page, pageSize 等)
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	// 合并预填参数 (例如专门的按标题查询接口)
	if preFill.Title != "" {
		req.Title = preFill.Title
	}
	if preFill.Style != "" {
		req.Style = preFill.Style
	}

	// 默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, cerr := service.GetSongSheets(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongSheetListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}

// UpdateSongListInfo 更新歌单信息
// @Tags     SongListModule
// @Summary  更新歌单信息 (管理员)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdateSongListRequest true "更新信息"
// @Success  200  {object} dto.BaseResponse
// @Router   /songList/update [post]
func UpdateSongListInfo(c *gin.Context) {
	req := dto.UpdateSongListRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.UpdateSongList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "更新成功"})
}

// UpdateSongListPic 更新歌单图片
// @Tags     SongListModule
// @Summary  更新歌单图片 (管理员)
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    id   formData int  true "歌单ID"
// @Param    file formData file true "图片文件"
// @Success  200  {object} dto.UpdateSongListPicResponse
// @Router   /songList/img/update [post]
func UpdateSongListPic(c *gin.Context) {
	reqID := c.GetString("request_id")
	idStr := c.PostForm("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "无效ID"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "请上传文件"})
		return
	}

	// 保存路径: static/uploads/songList
	// URL前缀: /user01/songlist (对应 minio.go 中的 GetSongListImg 路由)
	saveDir := filepath.Join(config.AppConfig.Upload.SavePath, "songList")
	urlPrefix := "/user01/songlist"

	fileUrl, err := fileutil.SaveUploadedFile(c, file, saveDir, urlPrefix)
	if err != nil {
		logger.Error("歌单图片保存失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.BaseResponse{Code: coder.FILE_SAVE_FAILED, Msg: "保存失败"})
		return
	}

	cerr := service.UpdateSongListPic(uint(id), fileUrl)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.UpdateSongListPicResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "更新成功", RequestID: reqID},
		Url:          fileUrl,
	})
}
