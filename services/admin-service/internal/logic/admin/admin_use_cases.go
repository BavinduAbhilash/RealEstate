package admin

import (
	"context"
	"database/sql"
	"errors"
)

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

type Store interface {
	ListListings(context.Context) ([]Listing, error)
	GetListing(context.Context, string) (*Listing, error)
	ReviewListing(context.Context, ReviewInput) (*Listing, error)
	ListVerification(context.Context) (*VerificationQueue, error)
	ReviewVerification(context.Context, ReviewInput) (*ReviewResult, error)
	ListTourJobs(context.Context) ([]TourJob, error)
	GetTourJob(context.Context, string) (*TourJob, error)
	UpdateTourJobStatus(context.Context, TourJobActionInput) (*TourJob, error)
	ListPayments(context.Context) ([]PaymentOrder, error)
	RefundPayment(context.Context, RefundInput) (*Refund, error)
	CreditOwner(context.Context, CreditInput) (*SellerCredit, error)
	ListUsers(context.Context) ([]User, error)
	UpdateUserStatus(context.Context, UserStatusInput) (*User, error)
	ListAuditLogs(context.Context) ([]AuditLog, error)
}
type AdminUseCases struct{ store Store }

func NewAdminUseCases(store Store) *AdminUseCases { return &AdminUseCases{store: store} }
func (s *AdminUseCases) ListListings(c context.Context) ([]Listing, error) {
	return s.store.ListListings(c)
}
func (s *AdminUseCases) GetListing(c context.Context, id string) (*Listing, error) {
	return s.store.GetListing(c, id)
}
func (s *AdminUseCases) ReviewListing(c context.Context, i ReviewInput) (*Listing, error) {
	return s.store.ReviewListing(c, i)
}
func (s *AdminUseCases) ListVerification(c context.Context) (*VerificationQueue, error) {
	return s.store.ListVerification(c)
}
func (s *AdminUseCases) ReviewVerification(c context.Context, i ReviewInput) (*ReviewResult, error) {
	return s.store.ReviewVerification(c, i)
}
func (s *AdminUseCases) ListTourJobs(c context.Context) ([]TourJob, error) {
	return s.store.ListTourJobs(c)
}
func (s *AdminUseCases) GetTourJob(c context.Context, id string) (*TourJob, error) {
	return s.store.GetTourJob(c, id)
}
func (s *AdminUseCases) UpdateTourJobStatus(c context.Context, i TourJobActionInput) (*TourJob, error) {
	return s.store.UpdateTourJobStatus(c, i)
}
func (s *AdminUseCases) ListPayments(c context.Context) ([]PaymentOrder, error) {
	return s.store.ListPayments(c)
}
func (s *AdminUseCases) RefundPayment(c context.Context, i RefundInput) (*Refund, error) {
	return s.store.RefundPayment(c, i)
}
func (s *AdminUseCases) CreditOwner(c context.Context, i CreditInput) (*SellerCredit, error) {
	return s.store.CreditOwner(c, i)
}
func (s *AdminUseCases) ListUsers(c context.Context) ([]User, error) { return s.store.ListUsers(c) }
func (s *AdminUseCases) UpdateUserStatus(c context.Context, i UserStatusInput) (*User, error) {
	return s.store.UpdateUserStatus(c, i)
}
func (s *AdminUseCases) ListAuditLogs(c context.Context) ([]AuditLog, error) {
	return s.store.ListAuditLogs(c)
}
