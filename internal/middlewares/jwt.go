package middlewares

import (
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/token" // 引用包
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4" // 引用 jwt
)

// JwtMiddleware 验证 Access Token 是否存在且有效
func JwtMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		currToken := c.GetHeader("Authorization")
		if currToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":       coder.AUTH_TOKEN_MISSING,
				"msg":        coder.GetErrorMessage(coder.AUTH_TOKEN_MISSING),
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		currToken = strings.TrimPrefix(currToken, "Bearer ")

		// 解析 Token
		claims, err := token.ParseAccessToken(currToken)
		if err != nil {
			var code int
			var msg string

			if ve, ok := err.(*jwt.ValidationError); ok {
				if ve.Errors&jwt.ValidationErrorMalformed != 0 {
					code = coder.AUTH_TOKEN_INVALID
					msg = "Token格式错误"
				} else if ve.Errors&(jwt.ValidationErrorExpired|jwt.ValidationErrorNotValidYet) != 0 {
					// 这是关键：返回 Access Token 过期
					code = coder.AUTH_TOKEN_EXPIRED
					msg = coder.GetErrorMessage(coder.AUTH_TOKEN_EXPIRED)
				} else {
					code = coder.AUTH_TOKEN_INVALID
					msg = coder.GetErrorMessage(coder.AUTH_TOKEN_INVALID)
				}
			} else {
				code = coder.AUTH_TOKEN_INVALID
				msg = err.Error()
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"code":       code,
				"msg":        msg,
				"request_id": c.GetString("request_id"),
			})
			c.Abort()
			return
		}

		// --- 解析成功，注入上下文 (原 JwtParse 的功能) ---
		c.Set("userId", claims.UserID)
		c.Set("userUuid", claims.UserUUID)
		c.Set("username", claims.UserName)
		c.Next()
	}
}

// JwtParse 解析 Access Token 并设置上下文
// func JwtParse(c *gin.Context) {
// 	currToken := c.GetHeader("Authorization")
// 	currToken = strings.TrimPrefix(currToken, "Bearer ")

// 	// 再次使用 ParseAccessToken
// 	claims, err := token.ParseAccessToken(currToken)
// 	if err != nil {
// 		// 理论上 JwtMiddleware 已经检查过了（除非令牌在中间件和这里之间过期，可能性极小）
// 		// 但为了安全再次检查
// 		if ve, ok := err.(*jwt.ValidationError); ok && ve.Errors&jwt.ValidationErrorExpired != 0 {
// 			c.JSON(http.StatusUnauthorized, gin.H{
// 				"code":       coder.AUTH_TOKEN_EXPIRED,
// 				"msg":        coder.GetErrorMessage(coder.AUTH_TOKEN_EXPIRED),
// 				"request_id": c.GetString("request_id"),
// 			})
// 			c.Abort()
// 			return
// 		}

// 		c.JSON(http.StatusUnauthorized, gin.H{
// 			"code":       coder.AUTH_TOKEN_INVALID,
// 			"msg":        "Token解析失败: " + err.Error(),
// 			"request_id": c.GetString("request_id"),
// 		})
// 		c.Abort()
// 		return
// 	}

// 	c.Set("userId", claims.UserID)
// 	c.Set("userUuid", claims.UserUUID)
// 	c.Set("username", claims.UserName)
// 	c.Next()
// }
