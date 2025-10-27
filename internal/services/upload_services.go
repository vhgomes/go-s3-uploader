package services

import (
	"bytes"
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type UploadService struct {
	s3Client *s3.Client
	config   *appconfig.Config
}

func NewUploadService(s3Client *s3.Client, cfg *appconfig.Config) *UploadService {
	return &UploadService{
		s3Client: s3Client,
		config:   cfg,
	}
}

// UploadFile faz upload de um arquivo para o S3
func (s *UploadService) UploadFile(ctx context.Context, fileName string, file []byte) error {
	// Valida o tamanho do arquivo
	if int64(len(file)) > s.config.S3.MaxFileSize {
		return fmt.Errorf("file size exceeds maximum allowed size: %d bytes", s.config.S3.MaxFileSize)
	}

	// Valida a extensão do arquivo
	if !s.isAllowedFileType(fileName) {
		return fmt.Errorf("file type not allowed: %s", fileName)
	}

	// Gera key única para o arquivo
	fileKey := s.generateFileKey(fileName)

	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.config.S3.UploadBucket),
		Key:           aws.String(fileKey),
		Body:          bytes.NewReader(file),
		ContentType:   aws.String(s.detectContentType(fileName, file)),
		ContentLength: aws.Int64(int64(len(file))),

		Metadata: map[string]string{
			"uploaded-by":   "go-s3-uploader",
			"upload-time":   time.Now().Format(time.RFC3339),
			"original-name": fileName,
			"file-size":     fmt.Sprintf("%d", len(file)),
		},

		// Configurações de segurança
		ServerSideEncryption: types.ServerSideEncryptionAes256,
	}

	_, err := s.s3Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to upload file to S3: %w", err)
	}

	return nil
}

// UploadFileWithMetadata faz upload com metadados customizados
func (s *UploadService) UploadFileWithMetadata(ctx context.Context, fileName string, file []byte, customMetadata map[string]string) error {
	if int64(len(file)) > s.config.S3.MaxFileSize {
		return fmt.Errorf("file size exceeds maximum allowed size: %d bytes", s.config.S3.MaxFileSize)
	}

	if !s.isAllowedFileType(fileName) {
		return fmt.Errorf("file type not allowed: %s", fileName)
	}

	fileKey := s.generateFileKey(fileName)

	// Merge dos metadados
	metadata := map[string]string{
		"uploaded-by":   "go-s3-uploader",
		"upload-time":   time.Now().Format(time.RFC3339),
		"original-name": fileName,
		"file-size":     fmt.Sprintf("%d", len(file)),
	}

	for k, v := range customMetadata {
		metadata[k] = v
	}

	input := &s3.PutObjectInput{
		Bucket:               aws.String(s.config.S3.UploadBucket),
		Key:                  aws.String(fileKey),
		Body:                 bytes.NewReader(file),
		ContentType:          aws.String(s.detectContentType(fileName, file)),
		ContentLength:        aws.Int64(int64(len(file))),
		Metadata:             metadata,
		ServerSideEncryption: types.ServerSideEncryptionAes256,
	}

	_, err := s.s3Client.PutObject(ctx, input)
	return err
}

// generateFileKey gera uma key única para o arquivo
func (s *UploadService) generateFileKey(fileName string) string {
	// Extrair extensão
	ext := filepath.Ext(fileName)
	// Remover a extensão do nome original
	nameWithoutExt := strings.TrimSuffix(fileName, ext)

	// Gerar timestamp único
	timestamp := time.Now().Format("20060102-150405")

	// URL encode no nome do arquivo
	encodedName := url.QueryEscape(nameWithoutExt)

	// Retornar key no formato: timestamp-encodedName.ext
	return fmt.Sprintf("%s-%s%s", timestamp, encodedName, ext)
}

// detectContentType detecta o tipo MIME do arquivo
func (s *UploadService) detectContentType(fileName string, file []byte) string {
	// Primeiro tenta pela extensão
	ext := strings.ToLower(filepath.Ext(fileName))

	contentTypes := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".pdf":  "application/pdf",
		".txt":  "text/plain",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".zip":  "application/zip",
		".json": "application/json",
	}

	if contentType, exists := contentTypes[ext]; exists {
		return contentType
	}

	// Fallback: detectar pelo conteúdo (apenas para tipos comuns)
	if len(file) > 8 {
		switch {
		case bytes.HasPrefix(file, []byte{0xFF, 0xD8, 0xFF}):
			return "image/jpeg"
		case bytes.HasPrefix(file, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
			return "image/png"
		case bytes.HasPrefix(file, []byte{0x25, 0x50, 0x44, 0x46}):
			return "application/pdf"
		case bytes.HasPrefix(file, []byte{0x50, 0x4B, 0x03, 0x04}):
			return "application/zip"
		}
	}

	// Fallback final
	return "application/octet-stream"
}

// isAllowedFileType verifica se o tipo de arquivo é permitido
func (s *UploadService) isAllowedFileType(fileName string) bool {
	ext := strings.ToLower(filepath.Ext(fileName))

	for _, allowedExt := range s.config.Security.AllowedFileExtensions {
		if ext == strings.ToLower(allowedExt) {
			return true
		}
	}

	return false
}

// GetAllowedExtensions retorna as extensões permitidas
func (s *UploadService) GetAllowedExtensions() []string {
	return s.config.Security.AllowedFileExtensions
}

// GetAllowedMimeTypes retorna os tipos MIME permitidos
func (s *UploadService) GetAllowedMimeTypes() []string {
	return s.config.Security.AllowedMimeTypes
}

// GetMaxFileSize retorna o tamanho máximo permitido
func (s *UploadService) GetMaxFileSize() int64 {
	return s.config.S3.MaxFileSize
}

// GenerateFileKey gera a key do arquivo (método público)
func (s *UploadService) GenerateFileKey(fileName string) string {
	return s.generateFileKey(fileName)
}

// UploadFileFromPath faz upload de um arquivo do filesystem
func (s *UploadService) UploadFileFromPath(ctx context.Context, filePath string) error {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	fileName := filepath.Base(filePath)
	return s.UploadFile(ctx, fileName, fileData)
}

// GetUploadStats retorna estatísticas de upload
func (s *UploadService) GetUploadStats() map[string]interface{} {
	return map[string]interface{}{
		"max_file_size":      s.config.S3.MaxFileSize,
		"allowed_extensions": s.config.Security.AllowedFileExtensions,
		"allowed_mime_types": s.config.Security.AllowedMimeTypes,
		"upload_bucket":      s.config.S3.UploadBucket,
	}
}
