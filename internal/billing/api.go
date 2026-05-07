package billing

import (
	"app/internal/server/api"
	"log/slog"
	"net/http"
	"os"

	"app/pkg/jsonutils"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v4"
)

type PlansDTO struct {
}

type ResourceDTO struct {
	URL string `json:"url"`
}

func GetPrices(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// FIX:

		//plans, err := srv.billing.Plans()
		//if err != nil {
		//	slog.Error("fetching billing plans", slog.String("error", err.Error()))
		//	return jsonutils.EncodeResponse(w, r, http.StatusServiceUnavailable, api.ErrDefaultResponse{Msg: "Failed to fetch billing plans."})
		//}
		data := PlansDTO{}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func GeneratePortal(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// FIX:

		//session.GetAccessTokenCtx(r.Context()) // NOTE: give session access to db, return struct with data from db

		//url, err := srv.billing.PortalURL(r.Context(), "", config.App.AppDomain) // FIX: redirect to dashboard
		//if err != nil {
		//	slog.Error("fetching billing plans", slog.String("error", err.Error()))
		//	return jsonutils.EncodeResponse(w, r, http.StatusServiceUnavailable, api.ErrDefaultResponse{Msg: "Failed to fetch billing plans."})
		//}
		//data := ResourceDTO{URL: url}
		//return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
		return nil
	}
}

func GenerateCheckout(srv *Service) api.Handler {
	type Body struct {
		Plan string `json:"plan"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		url, err := srv.billing.GenerateCheckoutSessionURL(r.Context(), body.Plan)
		if err != nil {
			slog.Error("generating billing checkout", slog.String("error", err.Error()))
			return jsonutils.EncodeResponse(w, r, http.StatusServiceUnavailable, api.ErrDefaultResponse{Msg: "Failed to generate billing checkout."})
		}
		data := ResourceDTO{URL: url}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func PaymentWebhook(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// 1. Initialize client
		apiKey := os.Getenv("PADDLE_API_KEY")
		client, err := paddle.New(apiKey)
		if err != nil {
			return err
		}
		_ = client

		// 2. Read and verify the webhook
		// Use the PADDLE_WEBHOOK_SECRET from your dashboard
		//payload, err := client.VerifyWebhookSignature(r, os.Getenv("PADDLE_WEBHOOK_SECRET"))
		//if err != nil {
		//	//http.Error(w, "Invalid signature", http.StatusUnauthorized)
		//	return err
		//}

		// 3. Handle specific events
		//switch payload.EventTypeName {
		//case "subscription.created":
		//	// Logic to update your PostgreSQL database
		//	// e.g., Update user status to 'active'
		//case "subscription.canceled":
		//	// Revoke API access
		//}

		w.WriteHeader(http.StatusOK)
		return nil
	}
}
