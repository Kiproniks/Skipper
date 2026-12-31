package s3

import (
	"skipper-backend/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	client *s3.Client
}

func NewS3(cfg config.S3Config) *S3 {
	return &S3{
		client: s3.NewFromConfig(aws.Config{
			Region:       cfg.Region,
			Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
			BaseEndpoint: &cfg.Endpoint,
		},
		),
	}
}
