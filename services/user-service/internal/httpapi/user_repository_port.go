package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/user-service/internal/repository"
)

type UserRepository interface {
	UpsertUser(ctx context.Context, input repository.AuthIdentity) (*repository.User, error)
	GetUser(ctx context.Context, userID string) (*repository.User, error)
	AssignRole(ctx context.Context, userID string, roleCode string) error
	UpsertOwnerProfile(ctx context.Context, input repository.OwnerProfileInput) (*repository.OwnerProfile, error)
	GetOwnerProfile(ctx context.Context, userID string) (*repository.OwnerProfile, error)
	UpsertBuyerProfile(ctx context.Context, input repository.BuyerProfileInput) (*repository.BuyerProfile, error)
	GetBuyerProfile(ctx context.Context, userID string) (*repository.BuyerProfile, error)
	UpdateUserStatus(ctx context.Context, userID string, status string) (*repository.User, error)
}
