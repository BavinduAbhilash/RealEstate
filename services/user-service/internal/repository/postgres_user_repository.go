package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) UpsertUser(ctx context.Context, input AuthIdentity) (*User, error) {
	if input.ProviderUID == "" {
		return nil, errors.New("provider_uid is required")
	}
	if input.UserID == "" {
		input.UserID = uuid.NewString()
	}
	if input.AuthProvider == "" {
		input.AuthProvider = "mock"
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	user, err := scanUser(tx.QueryRowContext(ctx, `
		INSERT INTO app_user.users (
			id, auth_provider, provider_uid, email, phone, display_name, status, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,'active',now(),now())
		ON CONFLICT (provider_uid) DO UPDATE
		SET email = coalesce(EXCLUDED.email, app_user.users.email),
			phone = coalesce(EXCLUDED.phone, app_user.users.phone),
			display_name = coalesce(EXCLUDED.display_name, app_user.users.display_name),
			updated_at = now()
		RETURNING id::text, auth_provider, provider_uid, coalesce(email,''), coalesce(phone,''), coalesce(display_name,''),
			status, created_at, updated_at
	`, input.UserID, input.AuthProvider, input.ProviderUID, nullableString(input.Email), nullableString(input.Phone), nullableString(input.DisplayName)))
	if err != nil {
		return nil, err
	}
	for _, role := range input.Roles {
		if err := assignRoleTx(ctx, tx, user.ID, role); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	user.Roles, err = r.userRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) GetUser(ctx context.Context, userID string) (*User, error) {
	user, err := scanUser(r.db.QueryRowContext(ctx, `
		SELECT id::text, auth_provider, provider_uid, coalesce(email,''), coalesce(phone,''), coalesce(display_name,''),
			status, created_at, updated_at
		FROM app_user.users
		WHERE id = $1
	`, userID))
	if err != nil {
		return nil, err
	}
	user.Roles, err = r.userRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) AssignRole(ctx context.Context, userID string, roleCode string) error {
	return assignRoleTx(ctx, r.db, userID, roleCode)
}

func (r *PostgresUserRepository) UpsertOwnerProfile(ctx context.Context, input OwnerProfileInput) (*OwnerProfile, error) {
	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}
	profile := &OwnerProfile{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO app_user.owner_profiles (
			id, user_id, full_name, preferred_language, verification_status, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,'not_started',now(),now())
		ON CONFLICT (user_id) DO UPDATE
		SET full_name = EXCLUDED.full_name,
			preferred_language = EXCLUDED.preferred_language,
			updated_at = now()
		RETURNING id::text, user_id::text, coalesce(full_name,''), coalesce(preferred_language,'en'),
			coalesce(verification_status,'not_started'), created_at, updated_at
	`, uuid.NewString(), input.UserID, nullableString(input.FullName), defaultString(input.PreferredLanguage, "en")).
		Scan(&profile.ID, &profile.UserID, &profile.FullName, &profile.PreferredLanguage, &profile.VerificationStatus, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = r.AssignRole(ctx, input.UserID, "OWNER")
	return profile, nil
}

func (r *PostgresUserRepository) GetOwnerProfile(ctx context.Context, userID string) (*OwnerProfile, error) {
	profile := &OwnerProfile{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, user_id::text, coalesce(full_name,''), coalesce(preferred_language,'en'),
			coalesce(verification_status,'not_started'), created_at, updated_at
		FROM app_user.owner_profiles
		WHERE user_id = $1
	`, userID).Scan(&profile.ID, &profile.UserID, &profile.FullName, &profile.PreferredLanguage, &profile.VerificationStatus, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return profile, nil
}

func (r *PostgresUserRepository) UpsertBuyerProfile(ctx context.Context, input BuyerProfileInput) (*BuyerProfile, error) {
	if input.UserID == "" {
		return nil, errors.New("user_id is required")
	}
	locations, err := json.Marshal(input.PreferredLocations)
	if err != nil {
		return nil, err
	}
	profile := &BuyerProfile{}
	var rawLocations []byte
	err = r.db.QueryRowContext(ctx, `
		INSERT INTO app_user.buyer_profiles (
			id, user_id, preferred_locations, budget_min_lkr, budget_max_lkr, created_at, updated_at
		)
		VALUES ($1,$2,$3::jsonb,$4,$5,now(),now())
		ON CONFLICT (user_id) DO UPDATE
		SET preferred_locations = EXCLUDED.preferred_locations,
			budget_min_lkr = EXCLUDED.budget_min_lkr,
			budget_max_lkr = EXCLUDED.budget_max_lkr,
			updated_at = now()
		RETURNING id::text, user_id::text, coalesce(preferred_locations,'[]'::jsonb),
			coalesce(budget_min_lkr,0)::float8, coalesce(budget_max_lkr,0)::float8, created_at, updated_at
	`, uuid.NewString(), input.UserID, string(locations), nullableFloat(input.BudgetMinLKR), nullableFloat(input.BudgetMaxLKR)).
		Scan(&profile.ID, &profile.UserID, &rawLocations, &profile.BudgetMinLKR, &profile.BudgetMaxLKR, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rawLocations, &profile.PreferredLocations)
	_ = r.AssignRole(ctx, input.UserID, "BUYER")
	return profile, nil
}

func (r *PostgresUserRepository) GetBuyerProfile(ctx context.Context, userID string) (*BuyerProfile, error) {
	profile := &BuyerProfile{}
	var rawLocations []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, user_id::text, coalesce(preferred_locations,'[]'::jsonb),
			coalesce(budget_min_lkr,0)::float8, coalesce(budget_max_lkr,0)::float8, created_at, updated_at
		FROM app_user.buyer_profiles
		WHERE user_id = $1
	`, userID).Scan(&profile.ID, &profile.UserID, &rawLocations, &profile.BudgetMinLKR, &profile.BudgetMaxLKR, &profile.CreatedAt, &profile.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rawLocations, &profile.PreferredLocations)
	return profile, nil
}

func (r *PostgresUserRepository) UpdateUserStatus(ctx context.Context, userID string, status string) (*User, error) {
	user, err := scanUser(r.db.QueryRowContext(ctx, `
		UPDATE app_user.users
		SET status = $2, updated_at = now()
		WHERE id = $1
		RETURNING id::text, auth_provider, provider_uid, coalesce(email,''), coalesce(phone,''), coalesce(display_name,''),
			status, created_at, updated_at
	`, userID, status))
	if err != nil {
		return nil, err
	}
	user.Roles, err = r.userRoles(ctx, user.ID)
	return user, err
}

func (r *PostgresUserRepository) userRoles(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT roles.code
		FROM app_user.user_roles user_roles
		JOIN app_user.roles roles ON roles.id = user_roles.role_id
		WHERE user_roles.user_id = $1
		ORDER BY roles.code
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := []string{}
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func assignRoleTx(ctx context.Context, db execer, userID string, roleCode string) error {
	if userID == "" || roleCode == "" {
		return nil
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO app_user.user_roles (user_id, role_id, created_at)
		SELECT $1, id, now()
		FROM app_user.roles
		WHERE code = $2
		ON CONFLICT (user_id, role_id) DO NOTHING
	`, userID, roleCode)
	if err != nil {
		return fmt.Errorf("assign role %s: %w", roleCode, err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner rowScanner) (*User, error) {
	var user User
	if err := scanner.Scan(&user.ID, &user.AuthProvider, &user.ProviderUID, &user.Email, &user.Phone, &user.DisplayName,
		&user.Status, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, err
	}
	return &user, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableFloat(value float64) any {
	if value <= 0 {
		return nil
	}
	return value
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
