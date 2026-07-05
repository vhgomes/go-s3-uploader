package services

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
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

var ErrBucketNotFound = fmt.Errorf("bucket not found")

func (s *UploadService) UploadFile(ctx context.Context, fileName string, file []byte) error {

	_, err := s.s3Client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.config.S3.UploadBucket),
	})
	if err != nil {
		return fmt.Errorf("bucket does not exist: %s: %w", s.config.S3.UploadBucket, ErrBucketNotFound)
	}

	if int64(len(file)) > s.config.S3.MaxFileSize {
		return fmt.Errorf("file size exceeds maximum allowed size: %d bytes", s.config.S3.MaxFileSize)
	}

	if !utils.IsAllowedExtension(fileName, s.GetAllowedExtensions()) {
		return fmt.Errorf("file type not allowed: %s", fileName)
	}

	fileKey := utils.GenerateFileKey(fileName)

	utils.Info("Uploading file to S3", zap.String("filename", fileName), zap.Int64("size", int64(len(file))), zap.String("file_key", fileKey))

	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.config.S3.UploadBucket),
		Key:           aws.String(fileKey),
		Body:          bytes.NewReader(file),
		ContentType:   aws.String(utils.DetectContentType(file, fileName)),
		ContentLength: aws.Int64(int64(len(file))),

		Metadata: map[string]string{
			"uploaded-by":   "go-s3-uploader",
			"upload-time":   time.Now().Format(time.RFC3339),
			"original-name": fileName,
			"file-size":     fmt.Sprintf("%d", len(file)),
		},

		ServerSideEncryption: types.ServerSideEncryptionAes256,
	}

	_, err = s.s3Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to upload file to S3: %w", err)
	}

	utils.Info("File uploaded successfully", zap.String("filename", fileName), zap.String("file_key", fileKey))

	return nil
}

func (s *UploadService) GetAllowedExtensions() []string {
	return s.config.Security.AllowedFileExtensions
}

func (s *UploadService) GetUploadStats() map[string]interface{} {
	return map[string]interface{}{
		"max_file_size":      s.config.S3.MaxFileSize,
		"allowed_extensions": s.config.Security.AllowedFileExtensions,
		"allowed_mime_types": s.config.Security.AllowedMimeTypes,
		"upload_bucket":      s.config.S3.UploadBucket,
	}
}
