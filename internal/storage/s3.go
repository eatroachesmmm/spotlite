package storage

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type BucketBasics struct {
	S3Client   *s3.Client
	BucketName string
}

func (s *BucketBasics) Upload(
	ctx context.Context,
	key string,
	filename string,
) error {
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Couldn't open file %v to upload. Here's why: %v\n", filename, err)
	} else {
		defer file.Close()
		_, err = s.S3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(s.BucketName),
			Key:    aws.String(key),
			Body:   file,
		})
		if err != nil {
			log.Printf("Couldn't upload file %v to S3. Here's why: %v\n", filename, err)
		} else {
			err = s3.NewObjectExistsWaiter(s.S3Client).Wait(
				ctx, &s3.HeadObjectInput{Bucket: aws.String(s.BucketName), Key: aws.String(key)}, time.Minute)
			if err != nil {
				log.Printf("Failed attempt to wait for object %s to exist.\n", key)
			}
		}
	}
	return err
}

func (s *BucketBasics) Delete(
	ctx context.Context,
	key string,
) error {
	// delete file from MinIO
	return nil
}

func (s *BucketBasics) GetPresignedURL(
	ctx context.Context,
	key string,
) (string, error) {
	// generate temporary URL
	return "", nil
}
