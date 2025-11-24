package middlewares

import (
	"go-basic-arch/internal/dao"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CasbinMiddleware 是一个 Gin 中间件，用于强制执行 Casbin 权限
func CasbinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 JwtParse 中间件获取 Subject (UserUUID)
		sub := c.GetString("userUuid")
		if sub == "" {
			logger.Warn("CasbinMiddleware: userUuid 未在上下文中设置 (JwtParse 可能未运行?)",
				zap.String("path", c.Request.URL.Path),
				zap.String("request_id", c.GetString("request_id")),
			)
			c.JSON(http.StatusForbidden, gin.H{
				"code":       coder.AUTH_PERMISSION_DENIED,
				"msg":        "无法识别用户身份",
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		// 2. 获取 Object (请求路径)
		obj := c.Request.URL.Path

		// 3. 获取 Action (HTTP 方法)
		act := c.Request.Method

		// 4. 强制执行
		enforcer := dao.Enforcer
		ok, err := enforcer.Enforce(sub, obj, act)
		if err != nil {
			logger.Error("Casbin Enforce 错误",
				zap.Error(err),
				zap.String("sub", sub),
				zap.String("obj", obj),
				zap.String("act", act),
				zap.String("request_id", c.GetString("request_id")),
			)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":       coder.CASBIN_POLICY_CHECK_FAILED,
				"msg":        "权限检查时发生内部错误",
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		// 5. 检查结果
		if !ok {
			logger.Warn("Casbin 权限拒绝",
				zap.String("sub", sub),
				zap.String("obj", obj),
				zap.String("act", act),
				zap.String("request_id", c.GetString("request_id")),
			)
			c.JSON(http.StatusForbidden, gin.H{
				"code":       coder.AUTH_PERMISSION_DENIED,
				"msg":        coder.GetErrorMessage(coder.AUTH_PERMISSION_DENIED),
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		// 权限通过
		c.Next()
	}
}
