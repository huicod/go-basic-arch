package middlewares

import (
	"go-basic-arch/pkg/coder"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RoleRequired 检查用户是否拥有指定的角色之一
// roles: 允许的角色列表，例如 "admin", "superadmin"
func RoleRequired(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取当前用户角色 (由 JwtMiddleware 设置)
		userRole := c.GetString("role")
		if userRole == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":       coder.AUTH_TOKEN_INVALID,
				"msg":        "无法获取用户角色信息",
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		// 2. 检查权限
		isAllowed := false
		for _, role := range roles {
			if userRole == role {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.JSON(http.StatusForbidden, gin.H{
				"code":       coder.AUTH_PERMISSION_DENIED,
				"msg":        coder.GetErrorMessage(coder.AUTH_PERMISSION_DENIED),
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
