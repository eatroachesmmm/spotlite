package storage

import (
	"context"
)

type Storage interface {
	Upload(
		ctx context.Context,
		key string,
		filename string,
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
