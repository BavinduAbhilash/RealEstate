package dto

import leadlogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"

type CreateRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	VisitorID string `json:"visitor_id"`
	Source    string `json:"source"`
}

func (r CreateRequest) Input(propertyID string) leadlogic.AnonymousLeadInput {
	return leadlogic.AnonymousLeadInput{
		PropertyID: propertyID,
		VisitorID:  r.VisitorID,
		Name:       r.Name,
		Email:      r.Email,
		Phone:      r.Phone,
		Message:    r.Message,
		Source:     r.Source,
	}
}
