package billing

import (
	"app/internal/config"
	"app/pkg/httpreq"
	"app/pkg/uid"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type PolarPlan struct {
	ID   string
	Name string
}

var (
	DeveloperPlan = PolarPlan{ID: "5c7cfa45-4b03-47b6-909f-422ea38189e2", Name: "developer"}
	StartPlan     = PolarPlan{ID: "395b843c-4a35-4285-a312-80508f1a74f8", Name: "start"}
	GrowthPlan    = PolarPlan{ID: "", Name: "growth"}
	ScalePlan     = PolarPlan{ID: "", Name: "scale"}
)

var PolarPlans = []PolarPlan{DeveloperPlan, StartPlan}

const (
	polarProductionURL = "https://api.polar.sh/v1"
	polarSandboxURL    = "https://sandbox-api.polar.sh/v1"
)

func NewPolar() *PolarBilling {
	//server := polargo.ServerSandbox
	//if config.App.IsProd {
	//	server = polargo.ServerProduction
	//}
	//client := polargo.New(polargo.WithSecurity(config.App.PolarAccessToken), polargo.WithServer(server))
	return &PolarBilling{
		//client: client,
	}
}

type PolarBilling struct {
	//client *polargo.Polar
}

func (b *PolarBilling) CheckoutURL(ctx context.Context, selectedPlan string) (string, error) {
	type AdHocPrice struct {
		AmountType    string `json:"amount_type"`    // "fixed"
		PriceAmount   int    `json:"price_amount"`   // In cents (e.g. 1000 for €10.00)
		PriceCurrency string `json:"price_currency"` // "eur"
	}
	type CheckoutCreateRequest struct {
		Products   []string `json:"products"`
		SuccessURL string   `json:"success_url"`
		// Mapping of Product ID to the ad-hoc price overrides
		Prices   map[string][]AdHocPrice `json:"prices,omitempty"`
		Metadata map[string]any          `json:"metadata,omitempty"`
	}
	type CheckoutResponse struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	productID := uid.NewPrefix("product")
	body := CheckoutCreateRequest{
		Products: []string{productID},
		Prices: map[string][]AdHocPrice{
			productID: {
				{
					AmountType:    "fixed",
					PriceAmount:   5550,
				},
			},
		},
	}
	data, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := httpreq.NewRequestWithContext[CheckoutResponse](ctx, http.MethodPost, fmt.Sprintf("%s/checkouts", polarSandboxURL), data, httpreq.WithAuthorization(config.App.PolarAccessToken))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

//func (b *Billing) CheckoutURL(ctx context.Context, selectedPlan string) (string, error) {
//	plans := make([]string, 0, len(Plans))
//	for _, plan := range Plans {
//		if plan.Name == selectedPlan {
//			plans = append([]string{plan.ID}, plans...)
//		} else {
//			plans = append(plans, plan.ID)
//		}
//	}
//	data, err := b.client.Checkouts.Create(ctx, components.CheckoutCreate{
//		Products:   plans,
//		SuccessURL: polargo.String("http://localhost:5173/gdpr?success=true"), // FIX:
//		ReturnURL:  polargo.String("http://localhost:5173"),                   // FIX:
//		//EmbedOrigin:        polargo.String("http://localhost:5173"),
//		ExternalCustomerID: polargo.String("random_user_id"),
//	})
//	if err != nil {
//		return "", err
//	}
//	checkoutURL, err := url.Parse(data.Checkout.URL)
//	if err != nil {
//		return "", err
//	}
//	q := checkoutURL.Query()
//	q.Set("theme", "light")
//	checkoutURL.RawQuery = q.Encode()
//	return checkoutURL.String(), nil
//}

//func (b *Billing) PortalURL(ctx context.Context, externalCustomerID string, returnURL string) (string, error) {
//	data, err := b.client.CustomerSessions.Create(ctx, operations.CreateCustomerSessionsCreateCustomerSessionCreateCustomerSessionCustomerExternalIDCreate(components.CustomerSessionCustomerExternalIDCreate{
//		ReturnURL:          &returnURL,
//		ExternalCustomerID: externalCustomerID,
//	}))
//	if err != nil {
//		return "", err
//	}
//	return data.CustomerSession.CustomerPortalURL, nil
//}

func (b *PolarBilling) PortalURL(ctx context.Context, externalCustomerID string, returnURL string) (string, error) {
	return "", nil
}
