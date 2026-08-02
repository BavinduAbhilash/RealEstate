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
type Service struct{ store Store }

func NewService(store Store) *Service                                { return &Service{store: store} }
func (s *Service) ListListings(c context.Context) ([]Listing, error) { return s.store.ListListings(c) }
func (s *Service) GetListing(c context.Context, id string) (*Listing, error) {
	return s.store.GetListing(c, id)
}
func (s *Service) ReviewListing(c context.Context, i ReviewInput) (*Listing, error) {
	return s.store.ReviewListing(c, i)
}
func (s *Service) ListVerification(c context.Context) (*VerificationQueue, error) {
	return s.store.ListVerification(c)
}
func (s *Service) ReviewVerification(c context.Context, i ReviewInput) (*ReviewResult, error) {
	return s.store.ReviewVerification(c, i)
}
func (s *Service) ListTourJobs(c context.Context) ([]TourJob, error) { return s.store.ListTourJobs(c) }
func (s *Service) GetTourJob(c context.Context, id string) (*TourJob, error) {
	return s.store.GetTourJob(c, id)
}
func (s *Service) UpdateTourJobStatus(c context.Context, i TourJobActionInput) (*TourJob, error) {
	return s.store.UpdateTourJobStatus(c, i)
}
func (s *Service) ListPayments(c context.Context) ([]PaymentOrder, error) {
	return s.store.ListPayments(c)
}
func (s *Service) RefundPayment(c context.Context, i RefundInput) (*Refund, error) {
	return s.store.RefundPayment(c, i)
}
func (s *Service) CreditOwner(c context.Context, i CreditInput) (*SellerCredit, error) {
	return s.store.CreditOwner(c, i)
}
func (s *Service) ListUsers(c context.Context) ([]User, error) { return s.store.ListUsers(c) }
func (s *Service) UpdateUserStatus(c context.Context, i UserStatusInput) (*User, error) {
	return s.store.UpdateUserStatus(c, i)
}
func (s *Service) ListAuditLogs(c context.Context) ([]AuditLog, error) {
	return s.store.ListAuditLogs(c)
}
