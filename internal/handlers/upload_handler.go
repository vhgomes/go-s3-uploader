package handlers

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vhgomes/go-s3-uploader/internal/services"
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
	// Obter arquivo do form
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "File is required",
			"details": err.Error(),
		})
		return
	}

	// Validar extensão do arquivo
	if !h.isValidFileExtension(file.Filename) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "File type not allowed",
			"details": fmt.Sprintf("Allowed extensions: %v", h.uploadService.GetAllowedExtensions()),
		})
		return
	}

	// Abrir arquivo
	openedFile, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to open file",
			"details": err.Error(),
		})
		return
	}
	defer openedFile.Close()

	// Ler arquivo para bytes
	fileBytes, err := io.ReadAll(openedFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to read file",
			"details": err.Error(),
		})
		return
	}

	// Fazer upload para S3
	err = h.uploadService.UploadFile(c.Request.Context(), file.Filename, fileBytes)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if strings.Contains(err.Error(), "file size exceeds maximum allowed size") {
			statusCode = http.StatusRequestEntityTooLarge
		}

		c.JSON(statusCode, gin.H{
			"error":   "Upload failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File uploaded successfully",
		"filename": file.Filename,
		"size":     file.Size,
		"key":      h.uploadService.GenerateFileKey(file.Filename),
	})
}

func (h *UploadHandler) UploadMultipleFiles(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid form data",
			"details": err.Error(),
		})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No files provided",
		})
		return
	}

	results := make([]map[string]interface{}, 0)
	errors := make([]string, 0)

	for _, file := range files {
		// Validar extensão
		if !h.isValidFileExtension(file.Filename) {
			errors = append(errors, fmt.Sprintf("%s: file type not allowed", file.Filename))
			continue
		}

		// Abrir e ler arquivo
		openedFile, err := file.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %s", file.Filename, err.Error()))
			continue
		}

		fileBytes, err := io.ReadAll(openedFile)
		openedFile.Close()

		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %s", file.Filename, err.Error()))
			continue
		}

		// Fazer upload
		err = h.uploadService.UploadFile(c.Request.Context(), file.Filename, fileBytes)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %s", file.Filename, err.Error()))
		} else {
			results = append(results, map[string]interface{}{
				"filename": file.Filename,
				"size":     file.Size,
				"status":   "uploaded",
				"key":      h.uploadService.GenerateFileKey(file.Filename),
			})
		}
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

	status := http.StatusOK
	if len(results) == 0 && len(errors) > 0 {
		status = http.StatusBadRequest
	}

	c.JSON(status, response)
}

func (h *UploadHandler) GetUploadConfig(c *gin.Context) {
	config := h.uploadService.GetUploadStats()

	c.JSON(http.StatusOK, gin.H{
		"config": config,
	})
}

// isValidFileExtension valida a extensão do arquivo
func (h *UploadHandler) isValidFileExtension(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExts := h.uploadService.GetAllowedExtensions()

	for _, allowedExt := range allowedExts {
		if ext == strings.ToLower(allowedExt) {
			return true
		}
	}
	return false
}
