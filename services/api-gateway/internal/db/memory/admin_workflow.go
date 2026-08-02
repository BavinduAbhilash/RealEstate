package memory

import (
	"time"

	"github.com/google/uuid"
)

func (s *Store) RefundPayment(adminID string, orderID string, input RefundInput) (*Refund, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	order := s.PaymentOrders[orderID]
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
	s.Refunds[refund.ID] = refund
	order.Status = statusRefunded
	order.UpdatedAt = now
	s.AddAuditLocked(adminID, "payment.refund", "payment_order", order.ID, map[string]any{"refund_id": refund.ID})
	return refund, nil
}

func (s *Store) CreditOwner(adminID string, orderID string, input CreditInput) (*SellerCredit, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	order := s.PaymentOrders[orderID]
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
	s.SellerCredits[credit.ID] = credit
	order.Status = statusCreditIssued
	s.AddAuditLocked(adminID, "payment.credit_owner", "payment_order", order.ID, map[string]any{"credit_id": credit.ID})
	return credit, nil
}
