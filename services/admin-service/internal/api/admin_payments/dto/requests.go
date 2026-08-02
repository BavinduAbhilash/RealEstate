package dto

type RefundRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}
type CreditRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}
