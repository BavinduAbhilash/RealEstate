package auth

import (
	"context"
	"errors"
	"os"
	"strings"
)

const (
	MockOwnerUserID      = "11111111-1111-1111-1111-111111111111"
	MockAdminUserID      = "22222222-2222-2222-2222-222222222222"
	MockSuperAdminUserID = "33333333-3333-3333-3333-333333333333"
	MockOwnerTwoUserID   = "44444444-4444-4444-4444-444444444444"
)

type Principal struct {
	UID    string
	Email  string
	Phone  string
	Roles  []string
	Claims map[string]any
}

type Verifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*Principal, error)
}

func NewVerifierFromEnv(ctx context.Context) (Verifier, error) {
	if strings.EqualFold(os.Getenv("AUTH_MODE"), "mock") || os.Getenv("APP_ENV") == "local" {
		return MockVerifier{}, nil
	}
	return NewFirebaseVerifier(ctx)
}

type MockVerifier struct{}

func (MockVerifier) VerifyIDToken(ctx context.Context, idToken string) (*Principal, error) {
	_ = ctx
	token := strings.TrimSpace(idToken)
	if token == "" {
		return nil, errors.New("missing Firebase ID token")
	}

	subject := strings.TrimPrefix(token, "dev-")
	subject = strings.ToLower(strings.TrimSpace(subject))

	uid := MockOwnerUserID
	email := "owner@local.test"
	roles := []string{"OWNER"}

	switch subject {
	case "admin":
		uid = MockAdminUserID
		email = "admin@local.test"
		roles = []string{"ADMIN"}
	case "super-admin", "superadmin":
		uid = MockSuperAdminUserID
		email = "super-admin@local.test"
		roles = []string{"SUPER_ADMIN"}
	case "owner2", "owner-two":
		uid = MockOwnerTwoUserID
		email = "owner2@local.test"
		roles = []string{"OWNER"}
	case "owner", "":
		uid = MockOwnerUserID
	default:
		if strings.Contains(subject, "admin") {
			uid = MockAdminUserID
			email = subject + "@local.test"
			roles = []string{"ADMIN"}
		} else {
			email = subject + "@local.test"
		}
	}

	return &Principal{
		UID:   uid,
		Email: email,
		Roles: roles,
		Claims: map[string]any{
			"mock": true,
		},
	}, nil
}
