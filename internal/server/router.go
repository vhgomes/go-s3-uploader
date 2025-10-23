package server

import (
	"context"
	"github.com/gin-gonic/gin"
)

func SetupRouter(ctx context.Context) *gin.Engine {
	router := gin.Default()
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"data":   "hello world",
		})
	})

	return router
}
