package api

import (
	"go-basic-arch/internal/dto"
	ginutil "go-basic-arch/internal/pkg/ginutil"
	"go-basic-arch/internal/service"
	"go-basic-arch/pkg/cerror"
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

// AddSong 添加歌曲
// @Tags     SongModule
// @Summary  添加歌曲 (同时上传文件)
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    singer_id    formData int    true "歌手ID"
// @Param    name         formData string true "歌名"
// @Param    introduction formData string false "简介"
// @Param    file         formData file   true "歌曲文件(mp3/flac)"
// @Param    pic          formData file   false "封面图片"
// @Param    lrc          formData file   false "歌词文件"
// @Success  200          {object} dto.AddSongResponse "添加成功"
// @Router   /song/add [post]
func AddSong(c *gin.Context) {
	// 1. 绑定普通字段
	// 注意：ShouldBind 也可以绑定 form-data 中的非文件字段
	req := dto.AddSongRequest{}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			Code: coder.INVALID_PARAMETER,
			Msg:  "参数解析失败: " + err.Error(),
		})
		return
	}

	reqID := c.GetString("request_id")
	uploadBase := config.AppConfig.Upload.SavePath

	// 2. 处理歌曲文件 (必填)
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "缺少歌曲文件"})
		return
	}
	// 保存歌曲: /user01/{fileName} -> 存到 static/uploads/song
	songPath, err := fileutil.SaveUploadedFile(c, file, filepath.Join(uploadBase, "song"), "/user01")
	if err != nil {
		logger.Error("歌曲保存失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.BaseResponse{Code: coder.FILE_SAVE_FAILED, Msg: "歌曲保存失败"})
		return
	}
	req.Url = songPath

	// 3. 处理图片 (选填)
	picFile, err := c.FormFile("pic")
	if err == nil {
		picPath, err := fileutil.SaveUploadedFile(c, picFile, filepath.Join(uploadBase, "songImg"), "/user01/singer/song")
		if err == nil {
			req.Pic = picPath
		}
	}

	// 4. 处理歌词 (选填)
	// 简单起见，这里假设存文件路径。如果存文本内容，需读取文件流。
	lrcFile, err := c.FormFile("lrc")
	if err == nil {
		// 假设没有单独的 lrc 路由，暂时不做特殊前缀，或者根据需求定
		lrcPath, err := fileutil.SaveUploadedFile(c, lrcFile, filepath.Join(uploadBase, "lyric"), "/lyric")
		if err == nil {
			req.Lyric = lrcPath
		}
	}

	// 5. 调用 Service
	cerr := service.AddSong(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: reqID,
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.AddSongResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "添加歌曲成功",
		},
	})
}

// GetSongList 获取歌曲列表
// @Tags     SongModule
// @Summary  获取歌曲列表
// @accept   application/json
// @Produce  application/json
// @Param    page        query int    false "页码"
// @Param    name        query string false "歌名"
// @Param    singer_id   query int    false "歌手ID"
// @Param    singer_name query string false "歌手名(模糊)"
// @Success  200         {object} dto.SongListResponse
// @Router   /song [get]
func GetSongList(c *gin.Context) {
	var req dto.SongListRequest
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

	list, total, cerr := service.GetSongList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongListResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      coder.SUCCESS,
			Msg:       "获取成功",
		},
		Data:  list,
		Total: total,
	})
}

// DeleteSong 删除歌曲
// @Tags     SongModule
// @Summary  删除歌曲
// @Security ApiKeyAuth
// @Param    id query int true "歌曲ID"
// @Success  200 {object} dto.BaseResponse
// @Router   /song/delete [delete]
func DeleteSong(c *gin.Context) {
	idStr := c.Query("id")
	id, _ := strconv.Atoi(idStr)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "无效ID"})
		return
	}

	cerr := service.DeleteSong(uint(id))
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}
	c.JSON(http.StatusOK, dto.BaseResponse{Code: coder.SUCCESS, Msg: "删除成功"})
}

// GetSongsBySingerName 根据歌手名模糊查询 (Demands 里的需求)
// @Tags     SongModule
// @Summary  根据歌手名模糊查询歌曲
// @Param    name query string true "歌手名"
// @Success  200 {object} dto.SongListResponse
// @Router   /song/singerName/detail [get]
func GetSongsBySingerName(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "歌手名不能为空"})
		return
	}

	// 复用 GetSongList 逻辑
	req := dto.SongListRequest{
		Page:       1,
		PageSize:   100, // 默认给多一点
		SingerName: name,
	}
	list, total, cerr := service.GetSongList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功"},
		Data:         list,
		Total:        total,
	})
}

// GetSongsBySingerID 获取指定歌手的歌曲列表
// @Tags     SongModule
// @Summary  获取指定歌手ID的歌曲列表
// @Param    singer_id query int true "歌手ID"
// @Success  200 {object} dto.SongListResponse
// @Router   /song/singer/detail [get]
func GetSongsBySingerID(c *gin.Context) {
	// 复用 GetSongList 逻辑，只需要确保 singer_id 传进去了

	var req dto.SongListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}
	// 强制校验
	if req.SingerId == 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "歌手ID不能为空"})
		return
	}

	list, total, cerr := service.GetSongList(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongListResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         list,
		Total:        total,
	})
}

// UpdateSongInfo 更新歌曲基本信息
// @Tags     SongModule
// @Summary  更新歌曲基本信息 (不包含文件)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body dto.UpdateSongRequest true "更新信息"
// @Success  200  {object} dto.BaseResponse "更新成功"
// @Router   /song/update [post]
func UpdateSongInfo(c *gin.Context) {
	req := dto.UpdateSongRequest{}
	if ginutil.BindAndValidate(c, &req) {
		return
	}

	cerr := service.UpdateSongInfo(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: c.GetString("request_id"),
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponse{
		RequestID: c.GetString("request_id"),
		Code:      coder.SUCCESS,
		Msg:       "更新成功",
	})
}

// UpdateSongPic 更新歌曲图片
// @Tags     SongModule
// @Summary  更新歌曲图片
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    id   formData int  true "歌曲ID"
// @Param    file formData file true "图片文件"
// @Success  200  {object} dto.UpdateSongUrlResponse "更新成功"
// @Router   /song/img/update [post]
func UpdateSongPic(c *gin.Context) {
	updateSongFile(c, "songImg", "/user01/singer/song", service.UpdateSongPic)
}

// UpdateSongUrl 更新歌曲文件 (MP3)
// @Tags     SongModule
// @Summary  更新歌曲音频文件
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    id   formData int  true "歌曲ID"
// @Param    file formData file true "音频文件"
// @Success  200  {object} dto.UpdateSongUrlResponse "更新成功"
// @Router   /song/url/update [post]
func UpdateSongUrl(c *gin.Context) {
	updateSongFile(c, "song", "/user01", service.UpdateSongUrl)
}

// UpdateSongLrc 更新歌词文件
// @Tags     SongModule
// @Summary  更新歌词文件 (.lrc)
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    id   formData int  true "歌曲ID"
// @Param    file formData file true "歌词文件"
// @Success  200  {object} dto.UpdateSongUrlResponse "更新成功"
// @Router   /song/lrc/update [post]
func UpdateSongLrc(c *gin.Context) {
	// 假设歌词存放在 static/uploads/lyric
	updateSongFile(c, "lyric", "/lyric", service.UpdateSongLrcUrl)
}

// updateSongFile 内部辅助函数：处理文件上传通用逻辑
func updateSongFile(c *gin.Context, subDir string, urlPrefix string, updateFunc func(uint, string) *cerror.CodeError) {
	reqID := c.GetString("request_id")

	// 1. 获取 ID
	idStr := c.PostForm("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.INVALID_PARAMETER,
			Msg:       "无效的歌曲ID",
		})
		return
	}

	// 2. 获取文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.INVALID_PARAMETER,
			Msg:       "请上传文件",
		})
		return
	}

	// 3. 保存文件
	saveDir := filepath.Join(config.AppConfig.Upload.SavePath, subDir)
	fileUrl, err := fileutil.SaveUploadedFile(c, file, saveDir, urlPrefix)
	if err != nil {
		logger.Error("文件保存失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.FILE_SAVE_FAILED,
			Msg:       "文件保存失败",
		})
		return
	}

	// 4. 调用 Service
	cerr := updateFunc(uint(id), fileUrl)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{
			RequestID: reqID,
			Code:      int(cerr.Code),
			Msg:       cerr.Msg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.UpdateSongUrlResponse{
		BaseResponse: dto.BaseResponse{
			RequestID: reqID,
			Code:      coder.SUCCESS,
			Msg:       "更新成功",
		},
		Url: fileUrl,
	})
}

// GetSongDetail 获取歌曲详情
// @Tags     SongModule
// @Summary  获取指定歌曲ID的信息 (包含统计)
// @accept   application/json
// @Produce  application/json
// @Param    id  query int true "歌曲ID"
// @Success  200 {object} dto.SongDetailResponse
// @Router   /song/detail [get]
func GetSongDetail(c *gin.Context) {
	var req dto.SongDetailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: "参数错误: " + err.Error()})
		return
	}

	info, cerr := service.GetSongDetail(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongDetailResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         *info,
	})
}

// GetSongStat 获取歌曲统计
// @Tags     SongModule
// @Summary  获取歌曲实时统计数据(播放/收藏等)
// @Param    id  query int true "歌曲ID"
// @Success  200 {object} dto.SongStatResponse
// @Router   /song/stat [get]
func GetSongStat(c *gin.Context) {
	var req dto.SongStatRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{Code: coder.INVALID_PARAMETER, Msg: err.Error()})
		return
	}

	info, cerr := service.GetSongStat(&req)
	if cerr != nil {
		c.JSON(http.StatusOK, dto.BaseResponse{Code: int(cerr.Code), Msg: cerr.Msg})
		return
	}

	c.JSON(http.StatusOK, dto.SongStatResponse{
		BaseResponse: dto.BaseResponse{Code: coder.SUCCESS, Msg: "获取成功", RequestID: c.GetString("request_id")},
		Data:         *info,
	})
}
