package server

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/middlewares"
)

func SetupRouter(ctx context.Context) *gin.Engine {
	router := gin.Default()

	// adicionado middleware de logging
	router.Use(middlewares.Logger())
	router.Use(middlewares.CorsDevMiddleware())

	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"data":   "hello world",
		})
	})

	return router
}
