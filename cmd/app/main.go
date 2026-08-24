package main

import (
	"context"
	"fmt"
	"net/http"
	"spotifylite/internal/storage"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("minio", "password", "")))
	if err != nil {
		fmt.Printf("Failed to load AWS configuration: %v\n", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("http://localhost:9000")
		o.UsePathStyle = true
	})

	bucketBasics := &storage.BucketBasics{
		S3Client:   client,
		BucketName: "music",
	}

	bucketBasics.Upload(context.Background(), "test_music.mp3", "test_music.mp3")

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprintln(w, "accepted GET")

		case http.MethodPost:
			fmt.Fprintln(w, "accepted POST")

		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
