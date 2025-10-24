package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"net/http"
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
