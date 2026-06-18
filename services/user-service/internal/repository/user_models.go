package repository

import "time"

type AuthIdentity struct {
	UserID       string
	ProviderUID  string
	AuthProvider string
	Email        string
	Phone        string
	DisplayName  string
	Roles        []string
}

type User struct {
	ID           string    `json:"id"`
	AuthProvider string    `json:"auth_provider"`
	ProviderUID  string    `json:"provider_uid"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	DisplayName  string    `json:"display_name,omitempty"`
	Status       string    `json:"status"`
	Roles        []string  `json:"roles"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type OwnerProfileInput struct {
	UserID            string
	FullName          string
	PreferredLanguage string
}

type OwnerProfile struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	FullName           string    `json:"full_name,omitempty"`
	PreferredLanguage  string    `json:"preferred_language"`
	VerificationStatus string    `json:"verification_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type BuyerProfileInput struct {
	UserID             string
	PreferredLocations []string
	BudgetMinLKR       float64
	BudgetMaxLKR       float64
}

type BuyerProfile struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	PreferredLocations []string  `json:"preferred_locations"`
	BudgetMinLKR       float64   `json:"budget_min_lkr,omitempty"`
	BudgetMaxLKR       float64   `json:"budget_max_lkr,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
