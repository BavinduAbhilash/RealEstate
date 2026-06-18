package storage

import (
	"context"
	"net/url"
)

type MockProvider struct {
	PublicBaseURL string
}

func (p MockProvider) SignedURL(ctx context.Context, input SignedURLInput) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "https://storage.example.com/private/" + url.PathEscape(input.Bucket) + "/" + url.PathEscape(input.Path) + "?signature=mock", nil
}

func (p MockProvider) PublicURL(ctx context.Context, bucket string, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	base := p.PublicBaseURL
	if base == "" {
		base = "https://cdn.example.com"
	}
	return base + "/" + url.PathEscape(bucket) + "/" + url.PathEscape(path), nil
}
