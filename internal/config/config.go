package config

import (
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

var App config

type config struct {
	// Server
	IsProd      bool   `env:"PROD" envDefault:"false"`
	Name        string `env:"NAME" envDefault:"eInvoiceAPI"`
	Addr        string `env:"ADDR" envDefault:":8080"`
	Description string `env:"DESCRIPTION" envDefault:"The best invoice API on the market for all your needs!"`

	// URLs
	ApiDomain  string `env:"API_DOMAIN" envDefault:"http://localhost:8080"`
	AppDomain  string `env:"APP_DOMAIN" envDefault:"http://localhost:5173"`
	ContactURL string `env:"CONTACT_URL" envDefault:"http://localhost:5173/contact/"`
	DocsURL    string `env:"DOCS_URL" envDefault:"http://localhost:5173/docs/"`
	TermsURL   string `env:"TOS_URL" envDefault:"http://localhost:5173/terms/"`

	// Database
	DSN string `env:"DSN,required"`

	// Secrets
	Secret string `env:"SECRET,required"`

	// Mail
	BrevoToken string `env:"BREVO_TOKEN"`
	SenderName string `env:"SENDER_NAME" envDefault:"eInvoiceAPI Support"`
	SenderFrom string `env:"SENDER_FROM" envDefault:"hello@einvoiceapi.eu"`

	// Billing
	PaddleAccessToken string `env:"PADDLE_ACCESS_TOKEN"`
	PolarAccessToken  string `env:"POLAR_ACCESS_TOKEN"`

	// Monitoring
	PostHogToken string `env:"POSTHOG_TOKEN"`
}

func Load() {
	_ = godotenv.Load(".env") // used for DEV only

	if err := env.Parse(&App); err != nil {
		log.Fatalf("❌ config load failed: %v", err)
	}
}
