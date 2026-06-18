package routes

import (
	"sync"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type Store struct {
	mu sync.RWMutex

	users               map[string]*User
	listings            map[string]*Listing
	listingBySlug       map[string]string
	mediaAssets         map[string]*MediaAsset
	uploadSessions      map[string]*UploadSession
	ownerVerifications  map[string]*OwnerVerification
	propertyDocuments   map[string]*PropertyDocument
	trustScores         map[string]*TrustScore
	paymentOrders       map[string]*PaymentOrder
	ordersByIdem        map[string]string
	paymentTransactions map[string]*PaymentTransaction
	webhookEvents       map[string]string
	invoices            map[string]*Invoice
	refunds             map[string]*Refund
	sellerCredits       map[string]*SellerCredit
	tours               map[string]*Tour
	tourBySlug          map[string]string
	tourJobs            map[string]*TourJob
	reconstructionJobs  map[string]*ReconstructionJob
	tourAssets          map[string]*TourAsset
	tourRooms           map[string]*TourRoom
	tourNodes           map[string]*TourNode
	tourEdges           map[string]*TourEdge
	tourHotspots        map[string]*TourHotspot
	aiJobs              map[string]*AIJob
	generatedMetadata   map[string]*GeneratedMetadata
	leads               map[string]*Lead
	analyticsEvents     map[string]*AnalyticsEvent
	dailyStats          map[string]*DailyPropertyStats
	notifications       map[string]*NotificationOutbox
	auditLogs           map[string]*AuditLog
	eventOutbox         eventOutbox
}

func NewStore() *Store {
	store := &Store{
		users:               map[string]*User{},
		listings:            map[string]*Listing{},
		listingBySlug:       map[string]string{},
		mediaAssets:         map[string]*MediaAsset{},
		uploadSessions:      map[string]*UploadSession{},
		ownerVerifications:  map[string]*OwnerVerification{},
		propertyDocuments:   map[string]*PropertyDocument{},
		trustScores:         map[string]*TrustScore{},
		paymentOrders:       map[string]*PaymentOrder{},
		ordersByIdem:        map[string]string{},
		paymentTransactions: map[string]*PaymentTransaction{},
		webhookEvents:       map[string]string{},
		invoices:            map[string]*Invoice{},
		refunds:             map[string]*Refund{},
		sellerCredits:       map[string]*SellerCredit{},
		tours:               map[string]*Tour{},
		tourBySlug:          map[string]string{},
		tourJobs:            map[string]*TourJob{},
		reconstructionJobs:  map[string]*ReconstructionJob{},
		tourAssets:          map[string]*TourAsset{},
		tourRooms:           map[string]*TourRoom{},
		tourNodes:           map[string]*TourNode{},
		tourEdges:           map[string]*TourEdge{},
		tourHotspots:        map[string]*TourHotspot{},
		aiJobs:              map[string]*AIJob{},
		generatedMetadata:   map[string]*GeneratedMetadata{},
		leads:               map[string]*Lead{},
		analyticsEvents:     map[string]*AnalyticsEvent{},
		dailyStats:          map[string]*DailyPropertyStats{},
		notifications:       map[string]*NotificationOutbox{},
		auditLogs:           map[string]*AuditLog{},
		eventOutbox:         eventOutbox{},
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
	s.notifications[notification.ID] = notification
}

func (s *Store) publishEventLocked(eventType string, payload map[string]any) {
	s.eventOutbox = append(s.eventOutbox, events.NewEnvelope(uuid.NewString(), eventType, mockProducerGateway, payload))
}

func (s *Store) addAuditLocked(actorUserID string, action string, entityType string, entityID string, metadata map[string]any) {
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
	s.auditLogs[log.ID] = log
}

func (s *Store) ensureTrustLocked(propertyID string) *TrustScore {
	trust := s.trustScores[propertyID]
	if trust != nil {
		return trust
	}
	trust = &TrustScore{ID: uuid.NewString(), PropertyID: propertyID, UpdatedAt: time.Now().UTC()}
	s.trustScores[propertyID] = trust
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
