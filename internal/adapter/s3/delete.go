package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func (c *S3) DeleteObject(
	ctx context.Context,
	bucket string,
	key string,
) error {
	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return fmt.Errorf(
			"delete object %q at bucket %q: %w",
			key, bucket, err,
		)
	}

	return nil
}
