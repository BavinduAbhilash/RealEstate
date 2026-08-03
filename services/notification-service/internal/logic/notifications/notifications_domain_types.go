package notifications

import "time"

type NotificationInput struct {
	SourceEventID string
	UserID        string
	Channel       string
	TemplateKey   string
	Payload       map[string]any
}

type NotificationRecord struct {
	ID            string         `json:"id"`
	SourceEventID string         `json:"source_event_id,omitempty"`
	UserID        string         `json:"user_id,omitempty"`
	Channel       string         `json:"channel"`
	TemplateKey   string         `json:"template_key"`
	Payload       map[string]any `json:"payload"`
	Status        string         `json:"status"`
	Attempts      int            `json:"attempts"`
	LastError     string         `json:"last_error,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	SentAt        *time.Time     `json:"sent_at,omitempty"`
}
