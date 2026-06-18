package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestUpsertUserAssignsRolesAndLoadsUserRoles(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO app_user.users")).
		WithArgs(sqlmock.AnyArg(), "mock", "dev-owner", "owner@example.test", nil, "Owner").
		WillReturnRows(sqlmock.NewRows([]string{"id", "auth_provider", "provider_uid", "email", "phone", "display_name", "status", "created_at", "updated_at"}).
			AddRow("user-1", "mock", "dev-owner", "owner@example.test", "", "Owner", "active", now, now))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO app_user.user_roles")).
		WithArgs("user-1", "OWNER").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT roles.code")).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"code"}).AddRow("OWNER"))

	repo := NewPostgresUserRepository(db)
	user, err := repo.UpsertUser(context.Background(), AuthIdentity{
		ProviderUID: "dev-owner",
		Email:       "owner@example.test",
		DisplayName: "Owner",
		Roles:       []string{"OWNER"},
	})
	if err != nil {
		t.Fatalf("upsert user: %v", err)
	}
	if user.ID != "user-1" || len(user.Roles) != 1 || user.Roles[0] != "OWNER" {
		t.Fatalf("user = %#v", user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
