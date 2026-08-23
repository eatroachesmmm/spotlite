package storage

import (
	"context"
	"io"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Storage struct {
	client *s3.Client
	bucket string
}

func (s *S3Storage) Upload(
	ctx context.Context,
	key string,
	file io.Reader,
	size int64,
	contentType string,
) error {
	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          file,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	}

	_, err := s.client.PutObject(ctx, input)
	if err != nil {
		log.Printf("Bucket %s does not exist.\n", s.bucket)
		return err
	}

	return nil
}

func (s *S3Storage) Delete(
	ctx context.Context,
	key string,
) error {
	// delete file from MinIO
	return nil
}

func (s *S3Storage) GetPresignedURL(
	ctx context.Context,
	key string,
) (string, error) {
	// generate temporary URL
	return "", nil
}
