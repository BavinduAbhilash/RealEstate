package events

import "time"

const (
	OutboxPending    = "pending"
	OutboxProcessed  = "processed"
	OutboxFailed     = "failed"
	OutboxDeadLetter = "dead_letter"
)

type OutboxRecord struct {
	Envelope    Envelope   `json:"envelope"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	LastError   string     `json:"last_error,omitempty"`
	AvailableAt time.Time  `json:"available_at"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
}
