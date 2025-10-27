package server

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/handlers"
	"github.com/vhgomes/go-s3-uploader/internal/middlewares"
)

func SetupRouter(ctx context.Context, bucketHandler *handlers.BucketHandler, uploadHandler *handlers.UploadHandler) *gin.Engine {
	router := gin.Default()

	// adicionado middleware de logging
	router.Use(middlewares.Logger())
	router.Use(middlewares.CorsDevMiddleware())

	// rota health check
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"data":   "health checked!",
		})
	})
	// Health
	router.GET("/health/s3", bucketHandler.S3Health)

	//Buckets
	router.GET("/buckets", bucketHandler.ListBuckets)
	router.GET("/objects", bucketHandler.ListObjects)

	// Uploads
	router.GET("/upload/config", uploadHandler.GetUploadConfig)
	router.POST("/upload", uploadHandler.UploadFile)
	router.POST("/upload/multiple", uploadHandler.UploadMultipleFiles)

	// PreSigned
	router.POST("/upload/presigned", uploadHandler.GeneratePresignedURL)

	return router
}
