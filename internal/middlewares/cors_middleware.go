package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/config"
)

func CorsMiddleware(cfg *config.Config) gin.HandlerFunc {
	allowed := cfg.Server.AllowedOrigins
	env := strings.ToLower(cfg.Server.Env)

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if env == "development" {
			c.Header("Access-Control-Allow-Origin", "*")
		} else {
			if origin != "" {
				for _, a := range allowed {
					if a == "*" || a == origin {
						c.Header("Access-Control-Allow-Origin", origin)
						break
					}
				}
			}
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}
