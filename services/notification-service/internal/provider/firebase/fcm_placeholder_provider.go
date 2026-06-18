package firebase

import (
	"context"
	"errors"

	"github.com/cryptogate/realestate/services/notification-service/internal/provider"
)

type FCMProvider struct{}

func (FCMProvider) SendPush(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	_ = ctx
	_ = message
	return nil, errors.New("firebase cloud messaging provider is a placeholder until credentials are configured")
}
