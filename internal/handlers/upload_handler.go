package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"net/http"
)

type UploadHandler struct {
	uploadService *services.UploadService
}

func NewUploadHandler(uploadService *services.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required", "details": err.Error()})
		return
	}

	fileKey, fileBytes, err := utils.ProcessFile(file, h.uploadService.GetAllowedExtensions())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.uploadService.UploadFile(c.Request.Context(), file.Filename, fileBytes); err != nil {
		c.JSON(utils.MapUploadError(err), gin.H{"error": "Upload failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.BuildUploadResponse(file, fileKey))
}

func (h *UploadHandler) UploadMultipleFiles(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data", "details": err.Error()})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No files provided"})
		return
	}

	results := make([]map[string]interface{}, 0)
	errors := make([]string, 0)

	for _, file := range files {
		fileKey, fileBytes, err := utils.ProcessFile(file, h.uploadService.GetAllowedExtensions())
		if err != nil {
			errors = append(errors, file.Filename+": "+err.Error())
			continue
		}

		if err := h.uploadService.UploadFile(c.Request.Context(), file.Filename, fileBytes); err != nil {
			errors = append(errors, file.Filename+": "+err.Error())
			continue
		}

		results = append(results, utils.BuildUploadResponse(file, fileKey))
	}

	status := http.StatusOK
	if len(results) == 0 && len(errors) > 0 {
		status = http.StatusBadRequest
	}

	response := gin.H{
		"uploaded": results,
		"total":    len(files),
		"success":  len(results),
		"failed":   len(errors),
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	c.JSON(status, response)
}

func (h *UploadHandler) GetUploadConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"config": h.uploadService.GetUploadStats()})
}
