package server

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/handlers"
	"github.com/vhgomes/go-s3-uploader/internal/middlewares"
)

func SetupRouter(ctx context.Context, bucketHandler *handlers.BucketHandler) *gin.Engine {
	router := gin.Default()

	// adicionado middleware de logging
	router.Use(middlewares.Logger())
	router.Use(middlewares.CorsDevMiddleware())

	// health check route
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"data":   "hello world",
		})
	})

	router.GET("/health/s3", bucketHandler.S3Health)
	router.GET("/buckets", bucketHandler.ListBuckets)

	return router
}
