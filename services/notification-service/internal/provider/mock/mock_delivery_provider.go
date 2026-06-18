package mock

import (
	"context"

	"github.com/cryptogate/realestate/services/notification-service/internal/provider"
	"github.com/google/uuid"
)

type DeliveryProvider struct{}

func (DeliveryProvider) SendEmail(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	return sent(ctx, "mock_email_")
}

func (DeliveryProvider) SendSMS(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	return sent(ctx, "mock_sms_")
}

func (DeliveryProvider) SendWhatsApp(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	return sent(ctx, "mock_whatsapp_")
}

func (DeliveryProvider) SendPush(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	return sent(ctx, "mock_push_")
}

func sent(ctx context.Context, prefix string) (*provider.DeliveryResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &provider.DeliveryResult{ProviderMessageID: prefix + uuid.NewString(), Status: "sent"}, nil
}
