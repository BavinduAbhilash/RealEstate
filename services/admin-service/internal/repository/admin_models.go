package repository

import "time"

type ActorContext struct {
	AdminUserID string
	IPAddress   string
	UserAgent   string
}

type ReviewInput struct {
	Actor    ActorContext
	EntityID string
	Approved bool
	Reason   string
}

type RefundInput struct {
	Actor          ActorContext
	PaymentOrderID string
	Amount         float64
	Reason         string
}

type CreditInput struct {
	Actor          ActorContext
	PaymentOrderID string
	Amount         float64
	Reason         string
}

type TourJobActionInput struct {
	Actor  ActorContext
	JobID  string
	Action string
}

type UserStatusInput struct {
	Actor  ActorContext
	UserID string
	Status string
}

type Listing struct {
	ID              string     `json:"id"`
	OwnerUserID     string     `json:"owner_user_id"`
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Description     string     `json:"description,omitempty"`
	PropertyType    string     `json:"property_type"`
	SaleOrRent      string     `json:"sale_or_rent"`
	Status          string     `json:"status"`
	PriceLKR        float64    `json:"price_lkr,omitempty"`
	AITourAvailable bool       `json:"ai_tour_available"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	PublishedAt     *time.Time `json:"published_at,omitempty"`
}

type OwnerVerification struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	Status           string     `json:"status"`
	VerificationType string     `json:"verification_type"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	ReviewedBy       string     `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
	RejectionReason  string     `json:"rejection_reason,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type PropertyDocument struct {
	ID              string     `json:"id"`
	PropertyID      string     `json:"property_id"`
	OwnerUserID     string     `json:"owner_user_id"`
	DocumentType    string     `json:"document_type"`
	MediaAssetID    string     `json:"media_asset_id"`
	Status          string     `json:"status"`
	ReviewedBy      string     `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	RejectionReason string     `json:"rejection_reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type VerificationQueue struct {
	OwnerVerifications []OwnerVerification `json:"owner_verifications"`
	PropertyDocuments  []PropertyDocument  `json:"property_documents"`
}

type ReviewResult struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Status     string `json:"status"`
}

type TourJob struct {
	ID                string     `json:"id"`
	PropertyID        string     `json:"property_id"`
	VideoMediaAssetID string     `json:"video_media_asset_id"`
	Status            string     `json:"status"`
	QualityScore      float64    `json:"quality_score,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	PaymentOrderID    string     `json:"payment_order_id,omitempty"`
	CreatedBy         string     `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}

type PaymentOrder struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	PropertyID      string    `json:"property_id,omitempty"`
	Purpose         string    `json:"purpose"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	Provider        string    `json:"provider"`
	ProviderOrderID string    `json:"provider_order_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Refund struct {
	ID             string     `json:"id"`
	PaymentOrderID string     `json:"payment_order_id"`
	Amount         float64    `json:"amount"`
	Currency       string     `json:"currency"`
	Reason         string     `json:"reason,omitempty"`
	Status         string     `json:"status"`
	CreatedBy      string     `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
}

type SellerCredit struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	Reason    string    `json:"reason,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID           string    `json:"id"`
	AuthProvider string    `json:"auth_provider"`
	ProviderUID  string    `json:"provider_uid"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	DisplayName  string    `json:"display_name,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID          string         `json:"id"`
	ActorUserID string         `json:"actor_user_id,omitempty"`
	Action      string         `json:"action"`
	EntityType  string         `json:"entity_type,omitempty"`
	EntityID    string         `json:"entity_id,omitempty"`
	IPAddress   string         `json:"ip_address,omitempty"`
	UserAgent   string         `json:"user_agent,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}
