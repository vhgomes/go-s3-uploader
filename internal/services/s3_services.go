package services

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appconfig "github.com/vhgomes/go-s3-uploader/internal/config"
	"github.com/vhgomes/go-s3-uploader/internal/responses"
	"time"
)

type S3Service struct {
	client *s3.Client
	config *appconfig.Config
}

func NewS3Service(cfg *appconfig.Config) (*S3Service, error) {
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if cfg.AWS.EndpointURL != "" {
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
		return nil, err
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.AWS.S3ForcePathStyle
	})

	return &S3Service{
		client: client,
		config: cfg,
	}, nil
}

// ListBuckets lista todos os buckets S3 disponíveis
func (s *S3Service) ListBuckets(ctx context.Context) ([]string, error) {
	result, err := s.client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}

	buckets := make([]string, 0, len(result.Buckets))
	for _, bucket := range result.Buckets {
		if bucket.Name != nil {
			buckets = append(buckets, *bucket.Name)
		}
	}

	return buckets, nil
}

// ListObjects listagem dos objetos de um bucket (paginação)
func (s *S3Service) ListObjects(ctx context.Context, bucket, prefix, continuationToken string, maxKeys int32) (responses.ListObjectsResponse, error) {
	input := &s3.ListObjectsV2Input{
		Bucket:            aws.String(bucket),
		Prefix:            aws.String(prefix),
		ContinuationToken: nil,
		MaxKeys:           aws.Int32(maxKeys),
	}

	if continuationToken != "" {
		input.ContinuationToken = aws.String(continuationToken)
	}

	resp, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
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

	return responses.ListObjectsResponse{
		Objects:               objects,
		IsTruncated:           *resp.IsTruncated,
		NextContinuationToken: aws.ToString(resp.NextContinuationToken),
		Prefix:                prefix,
		MaxKeys:               maxKeys,
		Total:                 len(objects),
	}, nil
}

// HealthCheck verifica se a conexão com S3 está funcionando
func (s *S3Service) HealthCheck(ctx context.Context) error {
	_, err := s.client.ListBuckets(ctx, &s3.ListBucketsInput{})
	return err
}

// GetClient retornar o cliente S3
func (s *S3Service) GetClient() *s3.Client {
	return s.client
}
