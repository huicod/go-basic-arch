package fileutil

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 定义允许的文件后缀
var (
	ImageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	AudioExts = map[string]bool{".mp3": true, ".wav": true, ".flac": true, ".m4a": true}
)

// SaveUploadedFile 保存上传的文件到指定目录，并返回相对 URL
// file: 上传的文件头
// dstDir: 目标文件夹 (如 "static/uploads/song")
// urlPrefix: URL前缀 (如 "/user01/singer/song")
func SaveUploadedFile(c *gin.Context, file *multipart.FileHeader, dstDir string, urlPrefix string) (string, error) {
	// 1. 确保目录存在
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return "", fmt.Errorf("创建存储文件目录失败: %w", err)
	}

	// 2. 生成唯一文件名 (防止重名覆盖: 时间戳 + 随机数/原始文件名)
	ext := filepath.Ext(file.Filename)
	// 使用纳秒级时间戳防止重名
	newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dstPath := filepath.Join(dstDir, newFileName)

	// 3. 保存文件
	if err := c.SaveUploadedFile(file, dstPath); err != nil {
		return "", fmt.Errorf("存储文件失败: %w", err)
	}

	// 4. 返回可访问的 URL 路径 (数据库里存这个)
	// 这里的 URL 不需要包含域名，前端拼接或后端返回完整路径皆可，通常存相对路径灵活性更高
	// 对应路由: /user01/singer/song/{fileName}
	fullURL := fmt.Sprintf("%s/%s", urlPrefix, newFileName)
	return fullURL, nil
}

// GetLocalPath 将 URL 文件名转换为本地绝对路径，并进行安全检查
// fileName: URL 中的文件名
// localBaseDir: 本地存储基准目录 (如 "./static/uploads/song")
func GetLocalPath(fileName, localBaseDir string) (string, error) {
	// 防止目录遍历攻击 (如 ../../etc/passwd)
	cleanName := filepath.Base(fileName)
	fullPath := filepath.Join(localBaseDir, cleanName)
	return fullPath, nil
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// IsImage 检查是否为图片
func IsImage(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ImageExts[ext]
}

// IsAudio 检查是否为音频
func IsAudio(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return AudioExts[ext]
}
