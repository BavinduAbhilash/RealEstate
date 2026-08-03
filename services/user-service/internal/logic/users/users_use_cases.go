package users

import (
	"context"
	"database/sql"
	"errors"
)

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

type Store interface {
	UpsertUser(context.Context, AuthIdentity) (*User, error)
	GetUser(context.Context, string) (*User, error)
	AssignRole(context.Context, string, string) error
	UpsertOwnerProfile(context.Context, OwnerProfileInput) (*OwnerProfile, error)
	GetOwnerProfile(context.Context, string) (*OwnerProfile, error)
	UpsertBuyerProfile(context.Context, BuyerProfileInput) (*BuyerProfile, error)
	GetBuyerProfile(context.Context, string) (*BuyerProfile, error)
	UpdateUserStatus(context.Context, string, string) (*User, error)
}

type UserUseCases struct{ store Store }

func NewUserUseCases(store Store) *UserUseCases { return &UserUseCases{store: store} }
func (s *UserUseCases) UpsertUser(ctx context.Context, input AuthIdentity) (*User, error) {
	return s.store.UpsertUser(ctx, input)
}
func (s *UserUseCases) GetUser(ctx context.Context, id string) (*User, error) {
	return s.store.GetUser(ctx, id)
}
func (s *UserUseCases) AssignRole(ctx context.Context, id, role string) error {
	return s.store.AssignRole(ctx, id, role)
}
func (s *UserUseCases) UpsertOwnerProfile(ctx context.Context, input OwnerProfileInput) (*OwnerProfile, error) {
	return s.store.UpsertOwnerProfile(ctx, input)
}
func (s *UserUseCases) GetOwnerProfile(ctx context.Context, id string) (*OwnerProfile, error) {
	return s.store.GetOwnerProfile(ctx, id)
}
func (s *UserUseCases) UpsertBuyerProfile(ctx context.Context, input BuyerProfileInput) (*BuyerProfile, error) {
	return s.store.UpsertBuyerProfile(ctx, input)
}
func (s *UserUseCases) GetBuyerProfile(ctx context.Context, id string) (*BuyerProfile, error) {
	return s.store.GetBuyerProfile(ctx, id)
}
func (s *UserUseCases) Suspend(ctx context.Context, id string) (*User, error) {
	return s.store.UpdateUserStatus(ctx, id, "suspended")
}
func (s *UserUseCases) Activate(ctx context.Context, id string) (*User, error) {
	return s.store.UpdateUserStatus(ctx, id, "active")
}
