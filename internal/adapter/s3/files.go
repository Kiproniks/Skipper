package s3

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"strings"
	"time"

	"skipper-backend/internal/domain"
	"skipper-backend/internal/domain/files"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

func (c *S3) PutFile(ctx context.Context, file domain.StoredFile, body io.ReadSeeker) error {
	return c.uploadObject(ctx, file.Bucket, file.ObjectKey, body, file.SizeBytes, file.ContentType, file.Checksum)
}

func (c *S3) HeadFile(ctx context.Context, bucket, key string) (*files.ObjectInfo, error) {
	result, err := c.client.HeadObject(ctx, &awss3.HeadObjectInput{
		Bucket:       &bucket,
		Key:          &key,
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if checksumUnsupported(err) {
		result, err = c.client.HeadObject(ctx, &awss3.HeadObjectInput{
			Bucket: &bucket,
			Key:    &key,
		})
	}
	if err != nil {
		var apiError smithy.APIError
		if errors.As(err, &apiError) && (apiError.ErrorCode() == "NotFound" || apiError.ErrorCode() == "NoSuchKey" || apiError.ErrorCode() == "404") {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	info := &files.ObjectInfo{
		SizeBytes:   aws.ToInt64(result.ContentLength),
		ContentType: aws.ToString(result.ContentType),
	}
	if result.ChecksumSHA256 != nil {
		info.Checksum, err = base64.StdEncoding.DecodeString(*result.ChecksumSHA256)
		if err != nil {
			return nil, fmt.Errorf("decode S3 checksum: %w", err)
		}
		return info, nil
	}
	if info.SizeBytes > files.MaxFileSize {
		return info, nil
	}
	object, err := c.client.GetObject(ctx, &awss3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil, err
	}
	defer object.Body.Close()
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(object.Body, files.MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if n != info.SizeBytes {
		return nil, errors.New("S3 object size changed during verification")
	}
	info.Checksum = hash.Sum(nil)
	return info, nil
}

func checksumUnsupported(err error) bool {
	var apiError smithy.APIError
	if !errors.As(err, &apiError) {
		return false
	}
	code := apiError.ErrorCode()
	return code == "NotImplemented" || code == "UnsupportedHeader" || ((code == "InvalidArgument" || code == "InvalidRequest") && strings.Contains(strings.ToLower(apiError.ErrorMessage()), "checksum"))
}

func (c *S3) PresignFile(ctx context.Context, file domain.StoredFile, ttl time.Duration) (string, error) {
	result, err := awss3.NewPresignClient(c.client).PresignGetObject(ctx, &awss3.GetObjectInput{
		Bucket:                     aws.String(file.Bucket),
		Key:                        aws.String(file.ObjectKey),
		ResponseContentType:        aws.String(file.ContentType),
		ResponseContentDisposition: aws.String(mime.FormatMediaType("attachment", map[string]string{"filename": file.Filename})),
		ResponseCacheControl:       aws.String("private, no-store"),
	}, func(opts *awss3.PresignOptions) {
		opts.Expires = ttl
	})
	if err != nil {
		return "", err
	}
	return result.URL, nil
}

func (c *S3) CheckFileBucket(ctx context.Context, bucket string) error {
	if bucket == "" {
		return nil
	}
	state, err := c.client.GetBucketVersioning(ctx, &awss3.GetBucketVersioningInput{
		Bucket: &bucket,
	})
	if err != nil {
		return fmt.Errorf("check file bucket versioning: %w", err)
	}
	if state.Status != "" {
		return errors.New("file registry requires a bucket with versioning never enabled")
	}
	return nil
}

func (c *S3) DeleteFile(ctx context.Context, bucket, key string) error {
	err := c.DeleteObject(ctx, bucket, key)
	var apiError smithy.APIError
	if errors.As(err, &apiError) && (apiError.ErrorCode() == "NoSuchKey" || apiError.ErrorCode() == "NotFound" || apiError.ErrorCode() == "404") {
		return nil
	}
	return err
}
