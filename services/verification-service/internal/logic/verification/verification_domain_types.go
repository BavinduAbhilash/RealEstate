package verification

import "time"

type IdentityVerificationInput struct {
	UserID           string
	VerificationType string
}

type PropertyDocumentInput struct {
	OwnerUserID  string
	PropertyID   string
	DocumentType string
	MediaAssetID string
}

type OwnerVerification struct {
	ID               string
	UserID           string
	Status           string
	VerificationType string
	SubmittedAt      *time.Time
	ReviewedBy       string
	ReviewedAt       *time.Time
	RejectionReason  string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type PropertyDocument struct {
	ID              string
	PropertyID      string
	OwnerUserID     string
	DocumentType    string
	MediaAssetID    string
	Status          string
	ReviewedBy      string
	ReviewedAt      *time.Time
	RejectionReason string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TrustScore struct {
	PropertyID            string    `json:"property_id"`
	PhoneVerified         bool      `json:"phone_verified"`
	EmailVerified         bool      `json:"email_verified"`
	OwnerIdentityVerified bool      `json:"owner_identity_verified"`
	DocumentsUploaded     bool      `json:"documents_uploaded"`
	LocationVerified      bool      `json:"location_verified"`
	AITourAvailable       bool      `json:"ai_tour_available"`
	LawyerReviewed        bool      `json:"lawyer_reviewed"`
	Score                 int       `json:"score"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type ReviewQueue struct {
	OwnerVerifications []OwnerVerification `json:"owner_verifications"`
	PropertyDocuments  []PropertyDocument  `json:"property_documents"`
}
