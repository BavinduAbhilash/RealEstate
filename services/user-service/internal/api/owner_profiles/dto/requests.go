package dto

import logic "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

type UpsertRequest struct {
	FullName          string `json:"full_name"`
	PreferredLanguage string `json:"preferred_language"`
}

func (r UpsertRequest) Input(id string) logic.OwnerProfileInput {
	return logic.OwnerProfileInput{UserID: id, FullName: r.FullName, PreferredLanguage: r.PreferredLanguage}
}
