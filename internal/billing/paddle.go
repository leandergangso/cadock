package billing

import (
	"app/internal/config"
	"context"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v4"
)

type PaddlePlans struct {
	ID    string
	Name  string
	Price string
}

var paddlePland = []PaddlePlans{}

func NewPaddle() (*PaddleBilling, error) {
	serverURL := paddle.SandboxBaseURL
	if config.App.IsProd {
		serverURL = paddle.ProductionBaseURL
	}
	client, err := paddle.New(
		config.App.PaddleAccessToken,
		paddle.WithBaseURL(serverURL),
	)
	if err != nil {
		return nil, err
	}
	return &PaddleBilling{
		client: client,
	}, nil
}

type PaddleBilling struct {
	client *paddle.SDK
}

func (b *PaddleBilling) GeneratePortalSessionURL(ctx context.Context, userID string) (string, error) {
	res, err := b.client.CreateCustomerPortalSession(ctx, &paddle.CreateCustomerPortalSessionRequest{
		CustomerID:      userID,
		SubscriptionIDs: []string{}, // NOTE: look into
	})
	if err != nil {
		return "", err
	}
	return res.URLs.General.Overview, nil
}

func (b *PaddleBilling) GenerateCheckoutSessionURL(ctx context.Context, userID string) (string, error) {
	res, err := b.client.CreateSubscriptionCharge(ctx, &paddle.CreateSubscriptionChargeRequest{
		SubscriptionID: "",
		EffectiveFrom:  "",
		Items:          []paddle.CreateSubscriptionChargeItems{},
		//OnPaymentFailure: &paddle.SubscriptionOnPaymentFailurePreventChange,
	})
	if err != nil {
		return "", err
	}
	_ = res
	return "", nil
}
