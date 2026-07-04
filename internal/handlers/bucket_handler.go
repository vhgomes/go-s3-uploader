package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
)

type BucketHandler struct {
	s3Service *services.S3Service
}

func NewBucketHandler(s3Service *services.S3Service) *BucketHandler {
	return &BucketHandler{
		s3Service: s3Service,
	}
}

func (h *BucketHandler) ListBuckets(c *gin.Context) {
	ctx := c.Request.Context()

	buckets, err := h.s3Service.ListBuckets(ctx)
	if err != nil {
		utils.Error("Failed to list buckets", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list buckets",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"buckets": buckets,
		"count":   len(buckets),
	})
}

func (h *BucketHandler) S3Health(c *gin.Context) {
	ctx := c.Request.Context()

	err := h.s3Service.HealthCheck(ctx)
	if err != nil {
		utils.Error("S3 health check failed", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"service": "s3",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "s3",
	})
}

func (h *BucketHandler) ListObjects(c *gin.Context) {
	bucket := c.Query("bucket")
	prefix := c.Query("prefix")
	maxKeys := int32(100)
	if mk := c.Query("max_keys"); mk != "" {
		if parsed, err := strconv.Atoi(mk); err == nil {
			maxKeys = int32(parsed)
		}
	}

	continuationToken := c.Query("continuation_token")

	result, err := h.s3Service.ListObjects(c.Request.Context(), bucket, prefix, continuationToken, maxKeys)
	if err != nil {
		utils.Error("Failed to list objects", err, zap.String("bucket", bucket))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
