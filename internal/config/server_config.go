package config

import (
	"strings"

	"github.com/vhgomes/go-s3-uploader/internal/utils"
)

type Config struct {
	Server   ServerConfig
	AWS      AWSConfig
	S3       S3Config
	Security SecurityConfig
}

type ServerConfig struct {
	Port           string
	Host           string
	Env            string
	AllowedOrigins []string
}

type AWSConfig struct {
	EndpointURL      string
	Region           string
	AccessKeyID      string
	SecretAccessKey  string
	S3ForcePathStyle bool
}

type S3Config struct {
	UploadBucket           string
	MaxFileSize            int64
	PresignedURLExpiration int
}

type SecurityConfig struct {
	AllowedFileExtensions []string
	AllowedMimeTypes      []string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:           utils.GetEnv("SERVER_PORT", "8080"),
			Host:           utils.GetEnv("SERVER_HOST", "0.0.0.0"),
			Env:            utils.GetEnv("ENVIRONMENT", "development"),
			AllowedOrigins: parseAllowedOrigins(utils.GetEnv("ALLOWED_ORIGINS", "*")),
		},
		AWS: AWSConfig{
			EndpointURL:      utils.GetEnv("AWS_ENDPOINT_URL", "http://localhost:4566"),
			Region:           utils.GetEnv("AWS_REGION", "us-east-1"),
			AccessKeyID:      utils.GetEnv("AWS_ACCESS_KEY_ID", "test"),
			SecretAccessKey:  utils.GetEnv("AWS_SECRET_ACCESS_KEY", "test"),
			S3ForcePathStyle: utils.GetEnvAsBool("AWS_S3_FORCE_PATH_STYLE", true),
		},
		S3: S3Config{
			UploadBucket:           utils.GetEnv("S3_UPLOAD_BUCKET", "uploads"),
			MaxFileSize:            utils.GetEnvAsInt64("S3_MAX_FILE_SIZE", 10<<20),
			PresignedURLExpiration: utils.GetEnvAsInt("S3_PRESIGNED_URL_EXPIRATION", 900),
		},
		Security: SecurityConfig{
			AllowedFileExtensions: parseExtensions(utils.GetEnv("ALLOWED_FILE_EXTENSIONS", ".jpg,.jpeg,.png,.pdf,.txt")),
			AllowedMimeTypes:      strings.Split(utils.GetEnv("ALLOWED_MIME_TYPES", "image/jpeg,image/png,application/pdf,text/plain"), ","),
		},
	}
}

func parseAllowedOrigins(origins string) []string {
	parts := strings.Split(origins, ",")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	return cleaned
}

func parseExtensions(extensions string) []string {
	exts := strings.Split(extensions, ",")
	cleaned := make([]string, 0, len(exts))
	for _, ext := range exts {
		ext = strings.TrimSpace(ext)
		if ext != "" {
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			cleaned = append(cleaned, strings.ToLower(ext))
		}
	}
	return cleaned
}
