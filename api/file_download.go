package api

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/fileutil"
	"go-basic-arch/pkg/logger"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// DownloadFile 文件下载
// @Tags     ResourceModule
// @Summary  通用文件下载
// @Param    fileName path string true "文件名"
// @Success  200 {file} binary
// @Failure  400 {object} dto.BaseResponse "参数错误"
// @Failure  404 {object} dto.BaseResponse "文件未找到"
// @Router   /download/{fileName} [get]
func DownloadFile(c *gin.Context) {
	fileName := c.Param("fileName")
	reqID := c.GetString("request_id")

	baseDir := filepath.Join(config.AppConfig.Upload.SavePath, "files")
	//1.检查文件名是否有效
	localPath, err := fileutil.GetLocalPath(fileName, baseDir)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponse{
			Code:      coder.INVALID_PARAMETER,
			Msg:       "非法的文件名",
			RequestID: reqID,
		})
		return
	}
	//2.检查文件是否存在
	if !fileutil.FileExists(localPath) {
		logger.Warn("下载文件不存在", zap.String("path", localPath))
		c.JSON(http.StatusNotFound, dto.BaseResponse{
			Code:      coder.RESOURCE_NOT_FOUND,
			Msg:       "文件不存在",
			RequestID: reqID,
		})
		return
	}
	encodedFileName := url.QueryEscape(fileName)
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	// c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+encodedFileName)
	c.Header("Content-Type", "application/octet-stream")

	c.File(localPath)
}
