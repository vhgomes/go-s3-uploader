package services

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/responses"
	"github.com/vhgomes/go-s3-uploader/internal/utils"
	"go.uber.org/zap"
)

type S3Service struct {
	client *s3.Client
	config *appconfig.Config
}

func NewS3Service(cfg *appconfig.Config) (*S3Service, error) {
	utils.Info("Initializing S3 service",
		zap.String("region", cfg.AWS.Region),
		zap.String("endpoint", cfg.AWS.EndpointURL),
	)

	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if cfg.AWS.EndpointURL != "" {
			utils.Debug("Using custom endpoint resolver",
				zap.String("endpoint", cfg.AWS.EndpointURL),
			)
			return aws.Endpoint{
				URL:               cfg.AWS.EndpointURL,
				HostnameImmutable: true,
				Source:            aws.EndpointSourceCustom,
			}, nil
		}

		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})

	awsCfg, err := awsconfig.LoadDefaultConfig(context.TODO(),
		awsconfig.WithRegion(cfg.AWS.Region),
		awsconfig.WithEndpointResolverWithOptions(customResolver),
		awsconfig.WithCredentialsProvider(aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     cfg.AWS.AccessKeyID,
				SecretAccessKey: cfg.AWS.SecretAccessKey,
			}, nil
		})),
	)
	if err != nil {
		utils.Error("Failed to load AWS configuration", err,
			zap.String("region", cfg.AWS.Region),
		)
		return nil, err
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.AWS.S3ForcePathStyle
	})

	utils.Info("S3 service initialized successfully",
		zap.Bool("path_style", cfg.AWS.S3ForcePathStyle),
	)

	return &S3Service{
		client: client,
		config: cfg,
	}, nil
}

func (s *S3Service) ListBuckets(ctx context.Context) ([]string, error) {
	utils.Debug("Listing buckets")

	result, err := s.client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		utils.Error("Failed to list buckets", err)
		return nil, err
	}

	buckets := make([]string, 0, len(result.Buckets))
	for _, bucket := range result.Buckets {
		if bucket.Name != nil {
			buckets = append(buckets, *bucket.Name)
		}
	}

	utils.Info("Buckets listed successfully",
		zap.Int("count", len(buckets)),
	)

	return buckets, nil
}

func (s *S3Service) ListObjects(ctx context.Context, bucket, prefix, continuationToken string, maxKeys int32) (responses.ListObjectsResponse, error) {
	utils.Debug("Listing objects",
		zap.String("bucket", bucket),
		zap.String("prefix", prefix),
		zap.Int32("max_keys", maxKeys),
	)

	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.config.S3.UploadBucket),
	})

	if err != nil {
		return responses.ListObjectsResponse{}, fmt.Errorf("bucket does not exist: %s: %w", s.config.S3.UploadBucket, ErrBucketNotFound)
	}

	input := &s3.ListObjectsV2Input{
		Bucket:            aws.String(bucket),
		Prefix:            aws.String(prefix),
		ContinuationToken: nil,
		MaxKeys:           aws.Int32(maxKeys),
	}

	if continuationToken != "" {
		input.ContinuationToken = aws.String(continuationToken)
		utils.Debug("Using continuation token",
			zap.String("token", continuationToken),
		)
	}

	resp, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		utils.Error("Failed to list objects", err,
			zap.String("bucket", bucket),
			zap.String("prefix", prefix),
		)
		return responses.ListObjectsResponse{}, err
	}

	objects := make([]responses.S3Object, 0, len(resp.Contents))
	for _, obj := range resp.Contents {
		if obj.Key != nil {
			lastModified := time.Time{}
			if obj.LastModified != nil {
				lastModified = *obj.LastModified
			}

			objects = append(objects, responses.S3Object{
				Key:          *obj.Key,
				Size:         *obj.Size,
				LastModified: lastModified,
			})
		}
	}

	utils.Info("Objects listed successfully",
		zap.String("bucket", bucket),
		zap.Int("count", len(objects)),
		zap.Bool("truncated", *resp.IsTruncated),
	)

	return responses.ListObjectsResponse{
		Objects:               objects,
		IsTruncated:           *resp.IsTruncated,
		NextContinuationToken: aws.ToString(resp.NextContinuationToken),
		Prefix:                prefix,
		MaxKeys:               maxKeys,
		Total:                 len(objects),
	}, nil
}

func (s *S3Service) HealthCheck(ctx context.Context) error {
	utils.Debug("Performing health check")

	_, err := s.client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err == nil {
		utils.Debug("Health check passed")
		return nil
	}

	if isCredentialsError(err) {
		utils.Error("Health check failed: invalid credentials", err)
		return fmt.Errorf("invalid credentials: %w", err)
	}

	if isConnectionError(err) {
		utils.Error("Health check failed: connection refused or unreachable", err)
		return fmt.Errorf("connection refused or unreachable: %w", err)
	}

	if isBucketNotFoundError(err) {
		utils.Error("Health check failed: bucket not found", err)
		return fmt.Errorf("bucket not found: %w", err)
	}

	utils.Error("Health check failed: unexpected S3 error", err)
	return fmt.Errorf("s3 health check failed: %w", err)
}

func isCredentialsError(err error) bool {
	var ae smithy.APIError
	if errors.As(err, &ae) {
		code := strings.ToLower(ae.ErrorCode())
		return code == "invalidaccesskeyid" || code == "invalidsecretkey" || code == "signaturedoesnotmatch"
	}
	return false
}

func isConnectionError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	if strings.Contains(strings.ToLower(err.Error()), "connection refused") || strings.Contains(strings.ToLower(err.Error()), "no such host") {
		return true
	}
	return false
}

func isBucketNotFoundError(err error) bool {
	var ae smithy.APIError
	if errors.As(err, &ae) {
		return strings.EqualFold(ae.ErrorCode(), "NoSuchBucket") || strings.EqualFold(ae.ErrorCode(), "NoSuchKey")
	}
	return false
}

func (s *S3Service) GetClient() *s3.Client {
	return s.client
}
