package invoice_test

import (
	"app/internal/account"
	"app/internal/billing"
	"app/internal/invoice"
	"app/internal/repo"
	"app/internal/server"
	"app/internal/workspace"
	"fmt"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
)

// TODO:
// mock postgres and services
// utalize a table-driven test - see TestValidateVatID()
// utalize golden files for comparison
// utalize *testing.F - FuzzParseInvoice(f *testing.F)
// utalize benchmarks for overview

func TestValidateVatID(t *testing.T) {
	tests := []struct {
		name  string
		vat   string
		valid bool
	}{
		{"Valid DE", "DE123456789", true},
		{"Valid FR", "FRXX123456789", true},
		{"Empty", "", false},
		{"Too short", "DE1", false},
	}
	_ = tests
	//for _, tt := range tests {
	//    t.Run(tt.name, func(t *testing.T) {
	//        if got := ValidateVatID(tt.vat); got != tt.valid {
	//            t.Errorf("ValidateVatID() = %v, want %v", got, tt.valid)
	//        }
	//    })
	//}
}

func TestGenerateInvoice(t *testing.T) {
	_, api := humatest.New(t)

	mockRepo := &repo.Postgres{}
	mockAccount := account.New(mockRepo, nil)
	mockBilling := billing.New(mockRepo, nil)
	mockInvoice := invoice.New(mockRepo)
	mockWorkspace := workspace.New(mockRepo, mockBilling, nil)

	server.OpenapiRoutes(api, &server.Services{
		Account:   mockAccount,
		Billing:   mockBilling,
		Invoice:   mockInvoice,
		Workspace: mockWorkspace,
	})

	token := "token"
	res := api.Post("/invoice", fmt.Sprintf("Authorization: Bearer %s", token), invoice.InvoiceInput{
		Accept: "application/pdf",
		Body: &invoice.InvoiceBody{
			Config: &invoice.InvoiceConfig{
				Template: "modern",
				Language: "en",
				Color:    "#00ff00",
				Logo:     "",
			},
			Invoice: &invoice.Invoice{
				Type:      "standard",
				Code:      "1234",
				IssueDate: "2026-01-01",
				Currency:  "EUR",
				Supplier: &invoice.Party{
					Name:        "Acme Corp seller",
					VatID:       "DE123456789",
					Street:      "Hauptstraße 1",
					City:        "Berlin",
					PostalCode:  "10115",
					CountryCode: "DE",
				},
				Customer: &invoice.Party{
					Name:        "Acme Corp customer",
					VatID:       "DE123456789",
					Street:      "Hauptstraße 1",
					City:        "Berlin",
					PostalCode:  "10115",
					CountryCode: "DE",
				},
				Lines: []*invoice.LineItem{
					{
						Description: "line description",
						Quantity:    10,
						UnitPrice:   523,
						TaxRate:     25,
					},
				},
			},
			Metadata: map[string]string{},
		},
	})
	if res.Code > 299 {
		t.Fatalf("bad status code: %v (body: %v)", res.Code, res.Body.String())
	}
	// TODO: continue validation check to ensure its correct - use golden PDF file (get pdf result, save it and check against it in the future)
}
