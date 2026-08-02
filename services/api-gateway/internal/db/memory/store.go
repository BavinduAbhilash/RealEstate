package memory

import (
	"sync"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type Store struct {
	Mu sync.RWMutex

	Users               map[string]*User
	Listings            map[string]*Listing
	ListingBySlug       map[string]string
	MediaAssets         map[string]*MediaAsset
	UploadSessions      map[string]*UploadSession
	OwnerVerifications  map[string]*OwnerVerification
	PropertyDocuments   map[string]*PropertyDocument
	TrustScores         map[string]*TrustScore
	PaymentOrders       map[string]*PaymentOrder
	OrdersByIdem        map[string]string
	PaymentTransactions map[string]*PaymentTransaction
	WebhookEvents       map[string]string
	Invoices            map[string]*Invoice
	Refunds             map[string]*Refund
	SellerCredits       map[string]*SellerCredit
	Tours               map[string]*Tour
	TourBySlug          map[string]string
	TourJobs            map[string]*TourJob
	ReconstructionJobs  map[string]*ReconstructionJob
	TourAssets          map[string]*TourAsset
	TourRooms           map[string]*TourRoom
	TourNodes           map[string]*TourNode
	TourEdges           map[string]*TourEdge
	TourHotspots        map[string]*TourHotspot
	AIJobs              map[string]*AIJob
	GeneratedMetadata   map[string]*GeneratedMetadata
	Leads               map[string]*Lead
	AnalyticsEvents     map[string]*AnalyticsEvent
	DailyStats          map[string]*DailyPropertyStats
	Notifications       map[string]*NotificationOutbox
	AuditLogs           map[string]*AuditLog
	EventOutbox         EventOutbox
}

func NewStore() *Store {
	store := &Store{
		Users:               map[string]*User{},
		Listings:            map[string]*Listing{},
		ListingBySlug:       map[string]string{},
		MediaAssets:         map[string]*MediaAsset{},
		UploadSessions:      map[string]*UploadSession{},
		OwnerVerifications:  map[string]*OwnerVerification{},
		PropertyDocuments:   map[string]*PropertyDocument{},
		TrustScores:         map[string]*TrustScore{},
		PaymentOrders:       map[string]*PaymentOrder{},
		OrdersByIdem:        map[string]string{},
		PaymentTransactions: map[string]*PaymentTransaction{},
		WebhookEvents:       map[string]string{},
		Invoices:            map[string]*Invoice{},
		Refunds:             map[string]*Refund{},
		SellerCredits:       map[string]*SellerCredit{},
		Tours:               map[string]*Tour{},
		TourBySlug:          map[string]string{},
		TourJobs:            map[string]*TourJob{},
		ReconstructionJobs:  map[string]*ReconstructionJob{},
		TourAssets:          map[string]*TourAsset{},
		TourRooms:           map[string]*TourRoom{},
		TourNodes:           map[string]*TourNode{},
		TourEdges:           map[string]*TourEdge{},
		TourHotspots:        map[string]*TourHotspot{},
		AIJobs:              map[string]*AIJob{},
		GeneratedMetadata:   map[string]*GeneratedMetadata{},
		Leads:               map[string]*Lead{},
		AnalyticsEvents:     map[string]*AnalyticsEvent{},
		DailyStats:          map[string]*DailyPropertyStats{},
		Notifications:       map[string]*NotificationOutbox{},
		AuditLogs:           map[string]*AuditLog{},
		EventOutbox:         EventOutbox{},
	}
	store.seed()
	return store
}

func (s *Store) addNotificationLocked(userID string, channel string, template string, payload map[string]any) {
	now := time.Now().UTC()
	notification := &NotificationOutbox{
		ID:          uuid.NewString(),
		UserID:      userID,
		Channel:     channel,
		TemplateKey: template,
		Payload:     payload,
		Status:      "sent",
		Attempts:    1,
		CreatedAt:   now,
		SentAt:      &now,
	}
	s.Notifications[notification.ID] = notification
}

func (s *Store) publishEventLocked(eventType string, payload map[string]any) {
	s.EventOutbox = append(s.EventOutbox, events.NewEnvelope(uuid.NewString(), eventType, mockProducerGateway, payload))
}

func (s *Store) AddAuditLocked(actorUserID string, action string, entityType string, entityID string, metadata map[string]any) {
	now := time.Now().UTC()
	log := &AuditLog{
		ID:          uuid.NewString(),
		ActorUserID: actorUserID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Metadata:    metadata,
		CreatedAt:   now,
	}
	s.AuditLogs[log.ID] = log
}

func (s *Store) ensureTrustLocked(propertyID string) *TrustScore {
	trust := s.TrustScores[propertyID]
	if trust != nil {
		return trust
	}
	trust = &TrustScore{ID: uuid.NewString(), PropertyID: propertyID, UpdatedAt: time.Now().UTC()}
	s.TrustScores[propertyID] = trust
	return trust
}

func calculateTrustScore(trust *TrustScore) int {
	score := 0
	if trust.PhoneVerified {
		score += 10
	}
	if trust.EmailVerified {
		score += 10
	}
	if trust.OwnerIdentityVerified {
		score += 20
	}
	if trust.DocumentsUploaded {
		score += 15
	}
	if trust.LocationVerified {
		score += 15
	}
	if trust.AITourAvailable {
		score += 15
	}
	if trust.LawyerReviewed {
		score += 15
	}
	if score > 100 {
		return 100
	}
	return score
}

func cloneListing(listing *Listing) *Listing {
	if listing == nil {
		return nil
	}
	copyListing := *listing
	copyListing.Features = append([]Feature(nil), listing.Features...)
	return &copyListing
}
