package routes

import (
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) createPaymentOrder(userID string, input paymentOrderInput, idempotencyKey string) (*PaymentOrder, error) {
	if !validPaymentPurpose(input.Purpose) {
		return nil, errValidation
	}
	if input.Amount <= 0 {
		input.Amount = amountForPurpose(input.Purpose)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if idempotencyKey != "" {
		if orderID := s.ordersByIdem[idempotencyKey]; orderID != "" {
			return s.paymentOrders[orderID], nil
		}
	}
	if input.PropertyID != "" {
		listing := s.listings[input.PropertyID]
		if listing == nil {
			return nil, errNotFound
		}
		if listing.OwnerUserID != userID {
			return nil, errForbidden
		}
	}
	now := time.Now().UTC()
	order := &PaymentOrder{
		ID:              uuid.NewString(),
		UserID:          userID,
		PropertyID:      input.PropertyID,
		Purpose:         input.Purpose,
		Amount:          input.Amount,
		Currency:        defaultString(input.Currency, "LKR"),
		Status:          statusPaymentPending,
		Provider:        "mock",
		ProviderOrderID: "mock_order_" + uuid.NewString(),
		Metadata:        input.Metadata,
		IdempotencyKey:  idempotencyKey,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.paymentOrders[order.ID] = order
	if idempotencyKey != "" {
		s.ordersByIdem[idempotencyKey] = order.ID
	}
	s.publishEventLocked(events.PaymentOrderCreatedV1, map[string]any{"payment_order_id": order.ID, "purpose": order.Purpose})
	return order, nil
}

func (s *Store) completeMockPayment(orderID string, providerEventID string, providerPaymentID string, status string, payload map[string]any) (*PaymentOrder, bool, error) {
	if providerEventID == "" {
		providerEventID = "mock_event_" + orderID
	}
	key := "mock:" + providerEventID

	s.mu.Lock()
	defer s.mu.Unlock()
	order := s.paymentOrders[orderID]
	if order == nil {
		return nil, false, errNotFound
	}
	if existingID := s.webhookEvents[key]; existingID != "" {
		return order, true, nil
	}
	s.webhookEvents[key] = uuid.NewString()
	now := time.Now().UTC()
	if status == "" || status == "payment_success" || status == "success" {
		order.Status = statusPaymentSuccess
		order.UpdatedAt = now
		transaction := &PaymentTransaction{
			ID:                  uuid.NewString(),
			PaymentOrderID:      order.ID,
			Provider:            "mock",
			ProviderPaymentID:   defaultString(providerPaymentID, "mock_payment_"+uuid.NewString()),
			Amount:              order.Amount,
			Currency:            order.Currency,
			Status:              statusPaymentSuccess,
			RawProviderResponse: payload,
			CreatedAt:           now,
		}
		s.paymentTransactions[transaction.ID] = transaction
		s.createPaidInvoiceLocked(order, now)
		s.publishEventLocked(events.PaymentSucceededV1, map[string]any{"payment_order_id": order.ID, "purpose": order.Purpose})
		if order.Purpose == "ai_tour" {
			s.completeTourPipelineLocked(order, now)
		}
		s.addNotificationLocked(order.UserID, "email", "payment.succeeded.v1", map[string]any{"payment_order_id": order.ID})
		return order, false, nil
	}
	order.Status = statusPaymentFailed
	order.UpdatedAt = now
	s.publishEventLocked(events.PaymentFailedV1, map[string]any{"payment_order_id": order.ID, "purpose": order.Purpose})
	s.addNotificationLocked(order.UserID, "email", "payment.failed.v1", map[string]any{"payment_order_id": order.ID})
	return order, false, nil
}

func (s *Store) createPaidInvoiceLocked(order *PaymentOrder, now time.Time) {
	invoice := &Invoice{
		ID:            uuid.NewString(),
		UserID:        order.UserID,
		InvoiceNumber: "INV-" + strings.ToUpper(order.ID[:8]),
		Status:        "paid",
		TotalAmount:   order.Amount,
		Currency:      order.Currency,
		IssuedAt:      &now,
		PaidAt:        &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	item := InvoiceItem{
		ID:          uuid.NewString(),
		InvoiceID:   invoice.ID,
		Description: strings.ReplaceAll(order.Purpose, "_", " "),
		Quantity:    1,
		UnitAmount:  order.Amount,
		TotalAmount: order.Amount,
		CreatedAt:   now,
	}
	invoice.Items = []InvoiceItem{item}
	s.invoices[invoice.ID] = invoice
}
