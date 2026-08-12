package storage

import (
	"context"
	"errors"
)

var (
	ErrKeyNotFound = errors.New("storage: key not found")
)

type Store interface {
	Name() string

	Open(ctx context.Context) error
	Close(ctx context.Context) error

	Get(ctx context.Context, key string) ([]byte, error)

	Put(ctx context.Context, key string, value []byte) error

	Delete(ctx context.Context, key string) error

	Exists(ctx context.Context, key string) (bool, error)

	Keys(ctx context.Context) ([]string, error)
}
