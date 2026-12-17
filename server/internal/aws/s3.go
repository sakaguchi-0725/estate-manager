package aws

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/cloudfront/sign"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/config"
)

type S3 struct {
	client        *s3.Client
	bucket        string
	uploadBaseURL string
	signer        *sign.URLSigner
}

func NewS3(ctx context.Context, region string, cfg *config.S3) (*S3, error) {
	awsCfg, err := loadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	key, err := sign.LoadPEMPrivKey(strings.NewReader(cfg.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("aws.NewS3: %w", err)
	}
	return &S3{
		client:        s3.NewFromConfig(awsCfg),
		bucket:        cfg.Bucket,
		uploadBaseURL: strings.TrimSuffix(cfg.UploadBaseURL, "/"),
		signer:        sign.NewURLSigner(cfg.KeyPairID, key),
	}, nil
}

func (s *S3) CreateUploadURL(_ context.Context, key string, expiresAt time.Time) (string, error) {
	url, err := s.signer.Sign(s.uploadBaseURL+"/"+key, expiresAt)
	if err != nil {
		return "", fmt.Errorf("aws.CreateUploadURL: %w", err)
	}
	return url, nil
}

func (s *S3) StatObject(ctx context.Context, key string) (int64, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		if _, ok := errors.AsType[*types.NotFound](err); ok {
			return 0, apperr.NotFound("画像が見つかりません").Wrap(err)
		}
		return 0, fmt.Errorf("aws.StatObject: %w", err)
	}
	return aws.ToInt64(out.ContentLength), nil
}

func (s *S3) GetObject(ctx context.Context, key string) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		if _, ok := errors.AsType[*types.NoSuchKey](err); ok {
			return nil, apperr.NotFound("画像が見つかりません").Wrap(err)
		}
		return nil, fmt.Errorf("aws.GetObject: %w", err)
	}
	defer func() { _ = out.Body.Close() }()
	body, err := io.ReadAll(out.Body)
	if err != nil {
		return nil, fmt.Errorf("aws.GetObject: %w", err)
	}
	return body, nil
}

func (s *S3) PutObject(ctx context.Context, key string, body []byte, contentType string) error {
	if _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String(contentType),
	}); err != nil {
		return fmt.Errorf("aws.PutObject: %w", err)
	}
	return nil
}

func (s *S3) DeleteObject(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("aws.DeleteObject: %w", err)
	}
	return nil
}
