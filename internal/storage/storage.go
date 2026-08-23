package storage

import (
	"context"
	"io"
)

type Storage interface {
	Upload(
		ctx context.Context,
		key string,
		file io.Reader,
		size int64,
		contentType string,
	) error

	Delete(
		ctx context.Context,
		key string,
	) error

	GetPresignedURL(
		ctx context.Context,
		key string,
	) (string, error)
}
