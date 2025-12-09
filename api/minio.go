package api

import (
	"go-basic-arch/internal/dto" // 引入 DTO 包
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/fileutil"
	"go-basic-arch/pkg/logger"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 通用文件处理函数
func serveFile(c *gin.Context, subDir string) {
	fileName := c.Param("fileName")
	reqID := c.GetString("request_id")
	// 1.检查文件名为空
	if fileName == "" {
		c.JSON(http.StatusNotFound, dto.BaseResponse{
			Code:      coder.RESOURCE_NOT_FOUND,
			Msg:       "文件名不能为空",
			RequestID: reqID,
		})
		return
	}
	baseDir := filepath.Join(config.AppConfig.Upload.SavePath, subDir)
	localPath, err := fileutil.GetLocalPath(fileName, baseDir)

	// 2.检查文件路径
	if err != nil {
		logger.Warn("非法的文件路径请求", zap.String("path", fileName), zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			Code:      coder.INVALID_PARAMETER,
			Msg:       "非法的文件名",
			RequestID: reqID,
		})
	}

	//3.检查文件是否存在
	if !fileutil.FileExists(localPath) {
		logger.Warn("文件不存在", zap.String("path", localPath))
		c.JSON(http.StatusNotFound, dto.BaseResponse{
			Code:      coder.RESOURCE_NOT_FOUND,
			Msg:       "资源未找到",
			RequestID: reqID,
		})
		return
	}
	//4.返回文件
	c.File(localPath)
}

// GetSongFile 获取歌曲文件 （MP3等）
// @Tags	ResourceModule
// @Summary 获取歌曲文件
// @Param 	fileName path string true "文件名"
// @Success	200 {file} binary
// @Router	/user01/{fileName} [get]
func GetSongFile(c *gin.Context) {
	// 对应 static/uploads/song
	serveFile(c, "song")
}

// GetSingerImg 获取歌手图片
// @Tags     ResourceModule
// @Summary  获取歌手图片
// @Param    fileName path string true "文件名"
// @Success  200 {file} binary
// @Router   /user01/singer/img/{fileName} [get]
func GetSingerImg(c *gin.Context) {
	// 对应 static/uploads/singer
	serveFile(c, "singer")
}

// GetSongListImg 获取歌单图片
// @Tags     ResourceModule
// @Summary  获取歌单图片
// @Param    fileName path string true "文件名"
// @Success  200 {file} binary
// @Router   /user01/songlist/{fileName} [get]
func GetSongListImg(c *gin.Context) {
	// 对应 static/uploads/songList
	serveFile(c, "songList")
}

// GetSongImg 获取歌曲封面图片
// @Tags     ResourceModule
// @Summary  获取歌曲封面图片
// @Param    fileName path string true "文件名"
// @Success  200 {file} binary
// @Router   /user01/singer/song/{fileName} [get]
func GetSongImg(c *gin.Context) {
	// 对应 static/uploads/songImg
	serveFile(c, "songImg")
}

// GetUserAvatar 获取用户头像
// @Tags     ResourceModule
// @Summary  获取用户头像
// @Param    fileName path string true "文件名"
// @Success  200 {file} binary
// @Router   /img/avatorImages/{fileName} [get]
func GetUserAvatar(c *gin.Context) {
	// 对应 static/uploads/avatar
	serveFile(c, "avatar")
}
