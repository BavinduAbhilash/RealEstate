package routes

import (
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) createLead(propertyID string, input leadInput) (*Lead, error) {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Phone) == "" || strings.TrimSpace(input.Message) == "" {
		return nil, errValidation
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	listing := s.listings[propertyID]
	if listing == nil || listing.Status != statusPublished {
		return nil, errNotFound
	}
	now := time.Now().UTC()
	lead := &Lead{
		ID:          uuid.NewString(),
		PropertyID:  listing.ID,
		OwnerUserID: listing.OwnerUserID,
		VisitorID:   input.VisitorID,
		Name:        strings.TrimSpace(input.Name),
		Email:       strings.TrimSpace(input.Email),
		Phone:       strings.TrimSpace(input.Phone),
		Message:     strings.TrimSpace(input.Message),
		Source:      defaultString(input.Source, "property_page"),
		Status:      "new",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.leads[lead.ID] = lead
	s.incrementDailyLocked(listing.ID, "lead_submitted", input.VisitorID)
	s.addNotificationLocked(listing.OwnerUserID, "email", "lead.created.v1", map[string]any{"lead_id": lead.ID, "property_id": listing.ID})
	s.publishEventLocked(events.LeadCreatedV1, map[string]any{"lead_id": lead.ID, "property_id": listing.ID})
	return lead, nil
}

func (s *Store) createAnalyticsEvent(input analyticsInput, userID string, userAgent string) (*AnalyticsEvent, error) {
	if input.EventType == "" {
		return nil, errValidation
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	event := &AnalyticsEvent{
		ID:           uuid.NewString(),
		PropertyID:   input.PropertyID,
		TourID:       input.TourID,
		UserID:       userID,
		AnonymousID:  input.AnonymousID,
		EventType:    input.EventType,
		EventPayload: input.EventPayload,
		UserAgent:    userAgent,
		CreatedAt:    now,
	}
	s.analyticsEvents[event.ID] = event
	if event.PropertyID != "" {
		s.incrementDailyLocked(event.PropertyID, event.EventType, event.AnonymousID)
	}
	s.publishEventLocked(events.AnalyticsEventRecordedV1, map[string]any{"event_id": event.ID, "event_type": event.EventType})
	return event, nil
}

func (s *Store) incrementDailyLocked(propertyID string, eventType string, anonymousID string) {
	date := time.Now().UTC().Format("2006-01-02")
	key := propertyID + ":" + date
	stats := s.dailyStats[key]
	if stats == nil {
		stats = &DailyPropertyStats{ID: uuid.NewString(), PropertyID: propertyID, Date: date}
		s.dailyStats[key] = stats
	}
	switch eventType {
	case "listing_view":
		stats.Views++
	case "tour_open":
		stats.TourOpens++
	case "lead_submitted":
		stats.Leads++
	case "save":
		stats.Saves++
	}
	if anonymousID != "" {
		stats.UniqueVisitors++
	}
}
