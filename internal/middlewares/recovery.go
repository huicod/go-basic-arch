package middlewares

import (
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/logger"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CustomRecovery 替换 Gin 默认的 Recovery，确保 Panic 返回 JSON
func CustomRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 检查是否是断开连接的错误 (broken pipe)
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				httpRequest, _ := httputil.DumpRequest(c.Request, false)
				if brokenPipe {
					logger.Error(c.Request.URL.Path,
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					// 如果是连接断开，无法写回状态码
					c.Error(err.(error))
					c.Abort()
					return
				}

				// 记录堆栈信息
				logger.Error("[Recovery from panic]",
					zap.Any("error", err),
					zap.String("request", string(httpRequest)),
					zap.String("stack", string(debug.Stack())),
				)

				// 返回标准 JSON 错误
				c.JSON(http.StatusInternalServerError, dto.BaseResponse{
					Code:      coder.DB_query_FAILED, // 或者定义一个 SERVER_PANIC 错误码
					Msg:       "服务器内部错误，请联系管理员",
					RequestID: c.GetString("request_id"),
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
