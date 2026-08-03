package dto

import logic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"

type CreateRequest struct {
	PropertyID string         `json:"property_id"`
	Purpose    string         `json:"purpose"`
	Amount     float64        `json:"amount"`
	Currency   string         `json:"currency"`
	Provider   string         `json:"provider"`
	Metadata   map[string]any `json:"metadata"`
}

func (r CreateRequest) Input(userID, key string) logic.CreateOrderInput {
	return logic.CreateOrderInput{UserID: userID, PropertyID: r.PropertyID, Purpose: r.Purpose, Amount: r.Amount, Currency: r.Currency, Provider: r.Provider, Metadata: r.Metadata, IdempotencyKey: key}
}
