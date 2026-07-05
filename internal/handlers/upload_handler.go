package handlers

import (
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/services"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
)

type UploadHandler struct {
	uploadService    *services.UploadService
	presignedService *services.PresignedService
}

func NewUploadHandler(uploadService *services.UploadService, presignedService *services.PresignedService) *UploadHandler {
	return &UploadHandler{
		uploadService:    uploadService,
		presignedService: presignedService,
	}
}

func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Error("File is required", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required", "details": err.Error()})
		return
	}

	fileKey, fileBytes, err := utils.ProcessFile(file, h.uploadService.GetAllowedExtensions())
	if err != nil {
		utils.Error("Failed to process file", err, zap.String("filename", file.Filename))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.uploadService.UploadFile(c.Request.Context(), file.Filename, fileBytes); err != nil {
		utils.Error("Upload failed", err, zap.String("filename", file.Filename))
		c.JSON(utils.MapUploadError(err), gin.H{"error": "Upload failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.BuildUploadResponse(file, fileKey))
}

func (h *UploadHandler) UploadMultipleFiles(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		utils.Error("Invalid form data", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data", "details": err.Error()})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		utils.Warn("No files provided in multiple upload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "No files provided"})
		return
	}

	const maxConcurrentUploads = 5

	type uploadResult struct {
		result map[string]interface{}
		err    string
	}

	resultsChan := make(chan uploadResult, len(files))
	defer close(resultsChan)

	semaphore := make(chan struct{}, maxConcurrentUploads)
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(f *multipart.FileHeader) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			fileKey, fileBytes, err := utils.ProcessFile(f, h.uploadService.GetAllowedExtensions())
			if err != nil {
				utils.Error("Failed to process file", err, zap.String("filename", f.Filename))
				resultsChan <- uploadResult{err: f.Filename + ": " + err.Error()}
				return
			}

			if err := h.uploadService.UploadFile(c.Request.Context(), f.Filename, fileBytes); err != nil {
				utils.Error("Upload failed", err, zap.String("filename", f.Filename))
				resultsChan <- uploadResult{err: f.Filename + ": " + err.Error()}
				return
			}

			resultsChan <- uploadResult{result: utils.BuildUploadResponse(f, fileKey)}
		}(file)
	}

	wg.Wait()

	results := make([]map[string]interface{}, 0)
	errors := make([]string, 0)

	for i := 0; i < len(files); i++ {
		uploadResult := <-resultsChan
		if uploadResult.err != "" {
			errors = append(errors, uploadResult.err)
		} else {
			results = append(results, uploadResult.result)
		}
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

func (h *UploadHandler) GeneratePresignedURL(c *gin.Context) {
	var req struct {
		Filename string `json:"filename" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Filename is required", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Filename is required",
		})
		return
	}

	ext := strings.ToLower(filepath.Ext(req.Filename))
	if !utils.IsAllowedExtension(ext, h.uploadService.GetAllowedExtensions()) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "File type not allowed",
		})
		return
	}

	response, err := h.presignedService.GeneratePresignedURL(c.Request.Context(), req.Filename)

	if err != nil {
		utils.Error("Failed to generate presigned URL", err, zap.String("filename", req.Filename))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate presigned URL",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}
