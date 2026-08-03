package dto

import logic "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

type UpsertRequest struct {
	PreferredLocations []string `json:"preferred_locations"`
	BudgetMinLKR       float64  `json:"budget_min_lkr"`
	BudgetMaxLKR       float64  `json:"budget_max_lkr"`
}

func (r UpsertRequest) Input(id string) logic.BuyerProfileInput {
	return logic.BuyerProfileInput{UserID: id, PreferredLocations: r.PreferredLocations, BudgetMinLKR: r.BudgetMinLKR, BudgetMaxLKR: r.BudgetMaxLKR}
}
