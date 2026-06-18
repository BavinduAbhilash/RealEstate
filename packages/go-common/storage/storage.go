package storage

import "context"

type SignedURLInput struct {
	Bucket string
	Path   string
}

type Provider interface {
	SignedURL(ctx context.Context, input SignedURLInput) (string, error)
	PublicURL(ctx context.Context, bucket string, path string) (string, error)
}
