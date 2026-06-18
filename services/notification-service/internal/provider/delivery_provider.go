package provider

import "context"

type Message struct {
	UserID      string
	Channel     string
	TemplateKey string
	Destination string
	Payload     map[string]any
}

type DeliveryResult struct {
	ProviderMessageID string
	Status            string
}

type EmailProvider interface {
	SendEmail(ctx context.Context, message Message) (*DeliveryResult, error)
}

type SMSProvider interface {
	SendSMS(ctx context.Context, message Message) (*DeliveryResult, error)
}

type WhatsAppProvider interface {
	SendWhatsApp(ctx context.Context, message Message) (*DeliveryResult, error)
}

type PushProvider interface {
	SendPush(ctx context.Context, message Message) (*DeliveryResult, error)
}
