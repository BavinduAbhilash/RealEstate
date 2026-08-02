package memory

import (
	"errors"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
)

const (
	statusDraft                = "draft"
	statusPendingReview        = "pending_review"
	statusApproved             = "approved"
	statusRejected             = "rejected"
	statusPublished            = "published"
	statusUnpublished          = "unpublished"
	statusPaymentPending       = "payment_pending"
	statusPaymentProcessing    = "payment_processing"
	statusPaymentSuccess       = "payment_success"
	statusPaymentFailed        = "payment_failed"
	statusRefundPending        = "refund_pending"
	statusRefunded             = "refunded"
	statusCreditIssued         = "credit_issued"
	statusTourQualityChecking  = "quality_checking"
	statusTourQualityFailed    = "quality_failed"
	statusTourPaymentRequired  = "payment_required"
	statusTourPaid             = "paid"
	statusTourQueued           = "queued_for_reconstruction"
	statusTourReconstructing   = "reconstructing"
	statusTourManifest         = "generating_manifest"
	statusTourReadyForReview   = "ready_for_review"
	statusTourPublished        = "published"
	statusTourCancelled        = "cancelled"
	visibilityPrivate          = "private"
	visibilityPublic           = "public"
	mockProducerGateway        = "api-gateway"
	defaultTourPaymentAmount   = 25000
	defaultVerificationAmount  = 5000
	defaultFeaturedAmount      = 7500
	defaultSubscriptionAmount  = 15000
	defaultCreditPackageAmount = 10000
)

var errNotFound = errors.New("not found")
var errForbidden = errors.New("forbidden")
var errConflict = errors.New("conflict")
var errValidation = errors.New("validation")

const (
	StatusApproved            = statusApproved
	StatusRejected            = statusRejected
	StatusPublished           = statusPublished
	StatusUnpublished         = statusUnpublished
	StatusPendingReview       = statusPendingReview
	StatusPaymentProcessing   = statusPaymentProcessing
	StatusTourQualityChecking = statusTourQualityChecking
	StatusTourPaymentRequired = statusTourPaymentRequired
	StatusTourPublished       = statusTourPublished
	StatusTourCancelled       = statusTourCancelled
)

var (
	ErrNotFound   = errNotFound
	ErrForbidden  = errForbidden
	ErrConflict   = errConflict
	ErrValidation = errValidation
)

type User struct {
	ID          string    `json:"id"`
	ProviderUID string    `json:"provider_uid"`
	Email       string    `json:"email,omitempty"`
	Phone       string    `json:"phone,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	Status      string    `json:"status"`
	Roles       []string  `json:"roles"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Listing struct {
	ID                        string     `json:"id"`
	OwnerUserID               string     `json:"owner_user_id,omitempty"`
	Slug                      string     `json:"slug"`
	Title                     string     `json:"title"`
	Description               string     `json:"description,omitempty"`
	PropertyType              string     `json:"property_type"`
	SaleOrRent                string     `json:"sale_or_rent"`
	Status                    string     `json:"status"`
	PriceLKR                  float64    `json:"price_lkr,omitempty"`
	Bedrooms                  int        `json:"bedrooms,omitempty"`
	Bathrooms                 int        `json:"bathrooms,omitempty"`
	FloorAreaSQFT             float64    `json:"floor_area_sqft,omitempty"`
	LandSizePerches           float64    `json:"land_size_perches,omitempty"`
	Floors                    int        `json:"floors,omitempty"`
	ParkingSpaces             int        `json:"parking_spaces,omitempty"`
	FurnishedStatus           string     `json:"furnished_status,omitempty"`
	AITourAvailable           bool       `json:"ai_tour_available"`
	Featured                  bool       `json:"featured"`
	Country                   string     `json:"country"`
	Province                  string     `json:"province,omitempty"`
	District                  string     `json:"district,omitempty"`
	City                      string     `json:"city,omitempty"`
	Area                      string     `json:"area,omitempty"`
	AddressPrivate            string     `json:"address_private,omitempty"`
	LatitudePrivate           float64    `json:"latitude_private,omitempty"`
	LongitudePrivate          float64    `json:"longitude_private,omitempty"`
	LatitudePublic            float64    `json:"latitude_public,omitempty"`
	LongitudePublic           float64    `json:"longitude_public,omitempty"`
	LocationPrivacy           string     `json:"location_privacy"`
	ExactLocationRevealPolicy string     `json:"exact_location_reveal_policy"`
	Features                  []Feature  `json:"features,omitempty"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
	PublishedAt               *time.Time `json:"published_at,omitempty"`
	RejectionReason           string     `json:"rejection_reason,omitempty"`
}

type Feature struct {
	Key   string `json:"feature_key"`
	Value string `json:"feature_value,omitempty"`
}

type MediaAsset struct {
	ID            string    `json:"id"`
	OwnerUserID   string    `json:"owner_user_id,omitempty"`
	PropertyID    string    `json:"property_id,omitempty"`
	MediaType     string    `json:"media_type"`
	Purpose       string    `json:"purpose"`
	StorageBucket string    `json:"storage_bucket"`
	StoragePath   string    `json:"storage_path,omitempty"`
	PublicURL     string    `json:"public_url,omitempty"`
	ContentType   string    `json:"content_type,omitempty"`
	SizeBytes     int64     `json:"size_bytes,omitempty"`
	Checksum      string    `json:"checksum,omitempty"`
	Status        string    `json:"status"`
	Visibility    string    `json:"visibility"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UploadSession struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id,omitempty"`
	PropertyID   string     `json:"property_id,omitempty"`
	MediaType    string     `json:"media_type"`
	Purpose      string     `json:"purpose"`
	StoragePath  string     `json:"storage_path"`
	UploadStatus string     `json:"upload_status"`
	UploadURL    string     `json:"upload_url"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type OwnerVerification struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id,omitempty"`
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
	OwnerUserID     string     `json:"owner_user_id,omitempty"`
	DocumentType    string     `json:"document_type"`
	MediaAssetID    string     `json:"media_asset_id"`
	Status          string     `json:"status"`
	ReviewedBy      string     `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	RejectionReason string     `json:"rejection_reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type TrustScore struct {
	ID                    string    `json:"id"`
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

type PaymentOrder struct {
	ID              string         `json:"id"`
	UserID          string         `json:"user_id,omitempty"`
	PropertyID      string         `json:"property_id,omitempty"`
	Purpose         string         `json:"purpose"`
	Amount          float64        `json:"amount"`
	Currency        string         `json:"currency"`
	Status          string         `json:"status"`
	Provider        string         `json:"provider"`
	ProviderOrderID string         `json:"provider_order_id,omitempty"`
	Metadata        map[string]any `json:"metadata"`
	IdempotencyKey  string         `json:"idempotency_key,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type PaymentTransaction struct {
	ID                  string         `json:"id"`
	PaymentOrderID      string         `json:"payment_order_id"`
	Provider            string         `json:"provider"`
	ProviderPaymentID   string         `json:"provider_payment_id,omitempty"`
	Amount              float64        `json:"amount"`
	Currency            string         `json:"currency"`
	Status              string         `json:"status"`
	RawProviderResponse map[string]any `json:"raw_provider_response"`
	CreatedAt           time.Time      `json:"created_at"`
}

type Invoice struct {
	ID            string        `json:"id"`
	UserID        string        `json:"user_id,omitempty"`
	InvoiceNumber string        `json:"invoice_number"`
	Status        string        `json:"status"`
	TotalAmount   float64       `json:"total_amount"`
	Currency      string        `json:"currency"`
	Items         []InvoiceItem `json:"items"`
	IssuedAt      *time.Time    `json:"issued_at,omitempty"`
	PaidAt        *time.Time    `json:"paid_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type InvoiceItem struct {
	ID          string    `json:"id"`
	InvoiceID   string    `json:"invoice_id"`
	Description string    `json:"description"`
	Quantity    int       `json:"quantity"`
	UnitAmount  float64   `json:"unit_amount"`
	TotalAmount float64   `json:"total_amount"`
	CreatedAt   time.Time `json:"created_at"`
}

type Refund struct {
	ID             string     `json:"id"`
	PaymentOrderID string     `json:"payment_order_id"`
	Amount         float64    `json:"amount"`
	Currency       string     `json:"currency"`
	Reason         string     `json:"reason,omitempty"`
	Status         string     `json:"status"`
	CreatedBy      string     `json:"created_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
}

type SellerCredit struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Amount    float64    `json:"amount"`
	Currency  string     `json:"currency"`
	Reason    string     `json:"reason,omitempty"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type Tour struct {
	ID                  string     `json:"id"`
	PropertyID          string     `json:"property_id"`
	Slug                string     `json:"slug"`
	Status              string     `json:"status"`
	StartNodeID         string     `json:"start_node_id,omitempty"`
	ManifestStoragePath string     `json:"manifest_storage_path,omitempty"`
	PublicAssetBaseURL  string     `json:"public_asset_base_url,omitempty"`
	Manifest            Manifest   `json:"manifest,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	PublishedAt         *time.Time `json:"published_at,omitempty"`
}

type TourJob struct {
	ID                string     `json:"id"`
	PropertyID        string     `json:"property_id"`
	VideoMediaAssetID string     `json:"video_media_asset_id"`
	Status            string     `json:"status"`
	QualityScore      float64    `json:"quality_score,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	PaymentOrderID    string     `json:"payment_order_id,omitempty"`
	CreatedBy         string     `json:"created_by,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	StartedAt         *time.Time `json:"started_at,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}

type TourAsset struct {
	ID            string    `json:"id"`
	TourID        string    `json:"tour_id"`
	AssetType     string    `json:"asset_type"`
	StorageBucket string    `json:"storage_bucket"`
	StoragePath   string    `json:"storage_path"`
	PublicURL     string    `json:"public_url,omitempty"`
	Format        string    `json:"format,omitempty"`
	SizeBytes     int64     `json:"size_bytes,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type TourRoom struct {
	ID        string    `json:"id"`
	TourID    string    `json:"tour_id,omitempty"`
	Name      string    `json:"name"`
	RoomType  string    `json:"room_type,omitempty"`
	SortOrder int       `json:"sort_order,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TourNode struct {
	ID           string    `json:"id"`
	TourID       string    `json:"tour_id,omitempty"`
	RoomID       string    `json:"room_id,omitempty"`
	NodeKey      string    `json:"node_key"`
	PositionX    float64   `json:"position_x"`
	PositionY    float64   `json:"position_y"`
	PositionZ    float64   `json:"position_z"`
	RotationX    float64   `json:"rotation_x"`
	RotationY    float64   `json:"rotation_y"`
	RotationZ    float64   `json:"rotation_z"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	SortOrder    int       `json:"sort_order,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type TourEdge struct {
	ID         string    `json:"id"`
	TourID     string    `json:"tour_id,omitempty"`
	FromNodeID string    `json:"from_node_id"`
	ToNodeID   string    `json:"to_node_id"`
	EdgeType   string    `json:"edge_type"`
	CreatedAt  time.Time `json:"created_at"`
}

type TourHotspot struct {
	ID          string    `json:"id"`
	TourID      string    `json:"tour_id,omitempty"`
	NodeID      string    `json:"node_id,omitempty"`
	Label       string    `json:"label"`
	Description string    `json:"description,omitempty"`
	HotspotType string    `json:"hotspot_type"`
	PositionX   float64   `json:"position_x,omitempty"`
	PositionY   float64   `json:"position_y,omitempty"`
	PositionZ   float64   `json:"position_z,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Manifest struct {
	TourID      string            `json:"tour_id"`
	PropertyID  string            `json:"property_id"`
	Version     int               `json:"version"`
	Asset       ManifestAsset     `json:"asset"`
	StartNodeID string            `json:"start_node_id"`
	Rooms       []ManifestRoom    `json:"rooms"`
	Nodes       []ManifestNode    `json:"nodes"`
	Hotspots    []ManifestHotspot `json:"hotspots"`
}

type ManifestAsset struct {
	Type   string `json:"type"`
	Format string `json:"format"`
	URL    string `json:"url"`
}

type ManifestRoom struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type,omitempty"`
	NodeIDs []string `json:"node_ids"`
}

type ManifestNode struct {
	ID           string    `json:"id"`
	RoomID       string    `json:"room_id,omitempty"`
	Position     []float64 `json:"position"`
	Rotation     []float64 `json:"rotation"`
	Next         []string  `json:"next"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
}

type ManifestHotspot struct {
	ID          string    `json:"id"`
	NodeID      string    `json:"node_id,omitempty"`
	Label       string    `json:"label"`
	Description string    `json:"description,omitempty"`
	Type        string    `json:"type"`
	Position    []float64 `json:"position,omitempty"`
}

type ReconstructionJob struct {
	ID              string         `json:"id"`
	TourJobID       string         `json:"tour_job_id"`
	ProviderName    string         `json:"provider_name"`
	ProviderJobID   string         `json:"provider_job_id,omitempty"`
	Status          string         `json:"status"`
	RequestPayload  map[string]any `json:"request_payload"`
	ResponsePayload map[string]any `json:"response_payload"`
	ErrorMessage    string         `json:"error_message,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type AIJob struct {
	ID            string         `json:"id"`
	PropertyID    string         `json:"property_id,omitempty"`
	TourID        string         `json:"tour_id,omitempty"`
	JobType       string         `json:"job_type"`
	ProviderName  string         `json:"provider_name"`
	Status        string         `json:"status"`
	InputPayload  map[string]any `json:"input_payload"`
	OutputPayload map[string]any `json:"output_payload"`
	ErrorMessage  string         `json:"error_message,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type GeneratedMetadata struct {
	ID           string         `json:"id"`
	PropertyID   string         `json:"property_id"`
	TourID       string         `json:"tour_id,omitempty"`
	MetadataType string         `json:"metadata_type"`
	LanguageCode string         `json:"language_code,omitempty"`
	Content      map[string]any `json:"content"`
	Reviewed     bool           `json:"reviewed"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type Lead struct {
	ID          string    `json:"id"`
	PropertyID  string    `json:"property_id"`
	BuyerUserID string    `json:"buyer_user_id,omitempty"`
	OwnerUserID string    `json:"owner_user_id,omitempty"`
	VisitorID   string    `json:"visitor_id,omitempty"`
	Name        string    `json:"name,omitempty"`
	Email       string    `json:"email,omitempty"`
	Phone       string    `json:"phone,omitempty"`
	Message     string    `json:"message,omitempty"`
	Source      string    `json:"source"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AnalyticsEvent struct {
	ID           string         `json:"id"`
	PropertyID   string         `json:"property_id,omitempty"`
	TourID       string         `json:"tour_id,omitempty"`
	UserID       string         `json:"user_id,omitempty"`
	AnonymousID  string         `json:"anonymous_id,omitempty"`
	EventType    string         `json:"event_type"`
	EventPayload map[string]any `json:"event_payload"`
	IPHash       string         `json:"ip_hash,omitempty"`
	UserAgent    string         `json:"user_agent,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}

type DailyPropertyStats struct {
	ID             string `json:"id"`
	PropertyID     string `json:"property_id"`
	Date           string `json:"date"`
	Views          int    `json:"views"`
	TourOpens      int    `json:"tour_opens"`
	Leads          int    `json:"leads"`
	Saves          int    `json:"saves"`
	UniqueVisitors int    `json:"unique_visitors"`
}

type NotificationOutbox struct {
	ID          string         `json:"id"`
	UserID      string         `json:"user_id,omitempty"`
	Channel     string         `json:"channel"`
	TemplateKey string         `json:"template_key"`
	Payload     map[string]any `json:"payload"`
	Status      string         `json:"status"`
	Attempts    int            `json:"attempts"`
	LastError   string         `json:"last_error,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	SentAt      *time.Time     `json:"sent_at,omitempty"`
}

type AuditLog struct {
	ID          string         `json:"id"`
	ActorUserID string         `json:"actor_user_id,omitempty"`
	Action      string         `json:"action"`
	EntityType  string         `json:"entity_type,omitempty"`
	EntityID    string         `json:"entity_id,omitempty"`
	IPAddress   string         `json:"ip_address,omitempty"`
	UserAgent   string         `json:"user_agent,omitempty"`
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
}

type EventOutbox = []events.Envelope
