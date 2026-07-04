package services

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/responses"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
)

type PresignedService struct {
	s3Client      *s3.Client
	config        *appconfig.Config
	presignClient *s3.PresignClient
}

func NewPresignedService(s3Client *s3.Client, cfg *appconfig.Config) *PresignedService {
	presignClient := s3.NewPresignClient(s3Client)

	return &PresignedService{
		s3Client:      s3Client,
		config:        cfg,
		presignClient: presignClient,
	}
}

func (s *PresignedService) GeneratePresignedURL(ctx context.Context, filename string) (*responses.PresignedURLResponse, error) {
	fileKey := utils.GenerateFileKey(filename)
	
	utils.Info("Generating presigned URL", zap.String("filename", filename), zap.String("file_key", fileKey))

	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.config.S3.UploadBucket),
		Key:         aws.String(fileKey),
		ContentType: aws.String(utils.DetectContentType(filename)),
	}

	req, err := s.presignClient.PresignPutObject(ctx, input, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(s.config.S3.PresignedURLExpiration) * time.Second
	})

	if err != nil {
		return nil, err
	}

	return &responses.PresignedURLResponse{
		URL:       req.URL,
		Method:    "PUT",
		ExpiresAt: time.Now().Add(time.Duration(s.config.S3.PresignedURLExpiration) * time.Second),
		FileKey:   fileKey,
		Filename:  filename,
		Headers:   map[string]string{},
	}, nil
}

func (s *PresignedService) isAllowedFileType(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowedExt := range s.config.Security.AllowedFileExtensions {
		if ext == strings.ToLower(allowedExt) {
			return true
		}
	}
	return false
}
