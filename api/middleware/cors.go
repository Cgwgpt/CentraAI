package middleware

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" || allowedOrigins == "*" {
		// 开发模式：允许所有来源（生产环境请务必配置 CORS_ALLOWED_ORIGINS）
		config.AllowAllOrigins = true
	} else {
		// 生产模式：白名单
		origins := strings.Split(allowedOrigins, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
		}
		config.AllowOrigins = origins
	}

	config.AllowCredentials = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	config.AllowHeaders = []string{"Authorization", "Content-Type", "X-Requested-With", "Accept", "Origin"}
	return cors.New(config)
}
