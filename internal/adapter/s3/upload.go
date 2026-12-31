package s3

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func (c *S3) UploadObject(
	ctx context.Context,
	bucket string,
	key string,
	body io.ReadSeeker,
	contentLength int64,
	contentType string,
) error {
	return c.uploadObject(ctx, bucket, key, body, contentLength, contentType, nil)
}

func (c *S3) uploadObject(
	ctx context.Context,
	bucket string,
	key string,
	body io.ReadSeeker,
	contentLength int64,
	contentType string,
	checksum []byte,
) error {
	_, err := body.Seek(0, io.SeekStart)
	if err != nil {
		return fmt.Errorf("seek upload body: %w", err)
	}

	input := &s3.PutObjectInput{
		Bucket:        &bucket,
		Key:           &key,
		Body:          body,
		ContentLength: &contentLength,
		ContentType:   &contentType,
	}
	if len(checksum) > 0 {
		input.ChecksumSHA256 = aws.String(base64.StdEncoding.EncodeToString(checksum))
	}

	_, err = c.client.PutObject(ctx, input)
	if len(checksum) > 0 && checksumUnsupported(err) {
		_, err = body.Seek(0, io.SeekStart)
		if err != nil {
			return fmt.Errorf("seek upload body: %w", err)
		}
		input.ChecksumSHA256 = nil
		_, err = c.client.PutObject(ctx, input, func(options *s3.Options) {
			options.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		})
	}
	if err != nil {
		return fmt.Errorf(
			"upload object %q to bucket %q: %w",
			key, bucket, err,
		)
	}

	return nil
}
