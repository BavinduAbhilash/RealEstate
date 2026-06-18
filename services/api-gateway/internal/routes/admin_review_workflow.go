package routes

import (
	"time"

	"github.com/google/uuid"
)

func (s *Store) refundPayment(adminID string, orderID string, input refundInput) (*Refund, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	order := s.paymentOrders[orderID]
	if order == nil {
		return nil, errNotFound
	}
	now := time.Now().UTC()
	amount := input.Amount
	if amount <= 0 {
		amount = order.Amount
	}
	refund := &Refund{
		ID:             uuid.NewString(),
		PaymentOrderID: order.ID,
		Amount:         amount,
		Currency:       order.Currency,
		Reason:         input.Reason,
		Status:         statusRefunded,
		CreatedBy:      adminID,
		CreatedAt:      now,
		ProcessedAt:    &now,
	}
	s.refunds[refund.ID] = refund
	order.Status = statusRefunded
	order.UpdatedAt = now
	s.addAuditLocked(adminID, "payment.refund", "payment_order", order.ID, map[string]any{"refund_id": refund.ID})
	return refund, nil
}

func (s *Store) creditOwner(adminID string, orderID string, input creditInput) (*SellerCredit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	order := s.paymentOrders[orderID]
	if order == nil {
		return nil, errNotFound
	}
	amount := input.Amount
	if amount <= 0 {
		amount = order.Amount
	}
	credit := &SellerCredit{
		ID:        uuid.NewString(),
		UserID:    order.UserID,
		Amount:    amount,
		Currency:  order.Currency,
		Reason:    input.Reason,
		Status:    "active",
		CreatedAt: time.Now().UTC(),
	}
	s.sellerCredits[credit.ID] = credit
	order.Status = statusCreditIssued
	s.addAuditLocked(adminID, "payment.credit_owner", "payment_order", order.ID, map[string]any{"credit_id": credit.ID})
	return credit, nil
}
