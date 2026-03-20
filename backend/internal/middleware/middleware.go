package middleware

import (
	"net/http"
	service "rustpbx-backend/internal/service/authService"
	"strings"

	"github.com/gin-gonic/gin"
)

// 白名单路径
var whitelist = []string{
	"/api/auth/login",
	"/api/auth/register",
	"/docs",
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// 白名单检查（无需认证的路径直接放行）
		for _, whitePath := range whitelist {
			if strings.HasPrefix(path, whitePath) {
				c.Next()
				return
			}
		}

		// 获取 Token
		token := getTokenFromRequest(c)
		if token == "" {
			// 直接用 c.JSON 返回未授权响应
			c.JSON(http.StatusUnauthorized, "未提供认证token")
			c.Abort()
			return
		}

		// 验证有状态 Token
		tokenInfo, err := service.ValidateStatefulToken(token)
		if err != nil {
			// 直接用 c.JSON 返回无效 token 响应
			c.JSON(http.StatusUnauthorized, "无效的token")
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", tokenInfo.UserID)
		c.Set("username", tokenInfo.Username)
		c.Set("uuid", tokenInfo.UUID)

		c.Next()
	}
}

func getTokenFromRequest(c *gin.Context) string {
	// 1. 从Header获取
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	// 2. 从Cookie获取
	if cookie, err := c.Cookie("token"); err == nil {
		return cookie
	}

	// 3. 从URL参数获取
	return c.Query("token")
}
