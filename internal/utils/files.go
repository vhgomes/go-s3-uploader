package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

func GenerateFileKey(fileName string) string {
	ext := filepath.Ext(fileName)
	nameWithoutExt := strings.TrimSuffix(fileName, ext)
	timestamp := time.Now().Format("20060102-150405")
	encodedName := url.QueryEscape(nameWithoutExt)
	return fmt.Sprintf("%s-%s%s", timestamp, encodedName, ext)
}

func DetectContentType(fileBytes []byte, filename string) string {
	if len(fileBytes) > 0 {
		detectedType := http.DetectContentType(fileBytes)
		if detectedType != "application/octet-stream" {
			return detectedType
		}
	}

	ext := strings.ToLower(filepath.Ext(filename))
	contentTypes := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".pdf":  "application/pdf",
		".txt":  "text/plain",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".zip":  "application/zip",
		".json": "application/json",
		".xml":  "application/xml",
		".csv":  "text/csv",
	}

	if contentType, exists := contentTypes[ext]; exists {
		return contentType
	}

	return "application/octet-stream"
}

func IsAllowedExtension(ext string, allowedExts []string) bool {
	for _, allowed := range allowedExts {
		if ext == strings.ToLower(allowed) {
			return true
		}
	}
	return false
}

func ProcessFile(fileHeader *multipart.FileHeader, allowedExts []string) (fileKey string, fileBytes []byte, err error) {
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !IsAllowedExtension(ext, allowedExts) {
		return "", nil, fmt.Errorf("file type not allowed: %s", fileHeader.Filename)
	}

	openedFile, err := fileHeader.Open()
	if err != nil {
		return "", nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer openedFile.Close()

	fileBytes, err = io.ReadAll(openedFile)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read file: %w", err)
	}

	fileKey = GenerateFileKey(fileHeader.Filename)
	return fileKey, fileBytes, nil
}

func BuildUploadResponse(fileHeader *multipart.FileHeader, fileKey string) map[string]interface{} {
	return map[string]interface{}{
		"filename": fileHeader.Filename,
		"size":     fileHeader.Size,
		"status":   "uploaded",
		"key":      fileKey,
	}
}

func MapUploadError(err error) int {
	if err != nil && strings.Contains(err.Error(), "file size exceeds maximum allowed size") {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusInternalServerError
}
