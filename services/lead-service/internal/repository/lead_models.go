package repository

import "time"

type AnonymousLeadInput struct {
	PropertyID string
	VisitorID  string
	Name       string
	Email      string
	Phone      string
	Message    string
	Source     string
}

type Lead struct {
	ID          string
	PropertyID  string
	BuyerUserID *string
	OwnerUserID string
	VisitorID   string
	Name        string
	Email       string
	Phone       string
	Message     string
	Source      string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
