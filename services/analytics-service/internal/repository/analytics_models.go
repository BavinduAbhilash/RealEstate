package repository

import "time"

type EventInput struct {
	PropertyID   string
	TourID       string
	UserID       string
	AnonymousID  string
	EventType    string
	EventPayload []byte
	IPHash       string
	UserAgent    string
}

type Event struct {
	ID          string
	PropertyID  string
	TourID      string
	UserID      string
	AnonymousID string
	EventType   string
	CreatedAt   time.Time
}

type DailyPropertyStat struct {
	PropertyID     string    `json:"property_id,omitempty"`
	Date           time.Time `json:"date"`
	Views          int       `json:"views"`
	TourOpens      int       `json:"tour_opens"`
	Leads          int       `json:"leads"`
	Saves          int       `json:"saves"`
	UniqueVisitors int       `json:"unique_visitors"`
}

type OwnerListingAnalytics struct {
	PropertyID     string              `json:"property_id"`
	Views          int                 `json:"views"`
	TourOpens      int                 `json:"tour_opens"`
	Leads          int                 `json:"leads"`
	Saves          int                 `json:"saves"`
	UniqueVisitors int                 `json:"unique_visitors"`
	Daily          []DailyPropertyStat `json:"daily"`
}

type AdminAnalyticsOverview struct {
	TotalEvents     int                 `json:"total_events"`
	ListingViews    int                 `json:"listing_views"`
	TourOpens       int                 `json:"tour_opens"`
	LeadsSubmitted  int                 `json:"leads_submitted"`
	ContactClicks   int                 `json:"contact_clicks"`
	WhatsAppClicks  int                 `json:"whatsapp_clicks"`
	UniqueVisitors  int                 `json:"unique_visitors"`
	DailyProperties []DailyPropertyStat `json:"daily_properties"`
}
