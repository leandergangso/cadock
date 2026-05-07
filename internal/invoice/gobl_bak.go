package invoice

//import (
//	"strconv"
//	"strings"
//	"time"
//
//	"github.com/invopop/gobl/addons/de/xrechnung"
//	"github.com/invopop/gobl/addons/de/zugferd"
//	"github.com/invopop/gobl/addons/fr/facturx"
//	"github.com/invopop/gobl/bill"
//	"github.com/invopop/gobl/cal"
//	"github.com/invopop/gobl/cbc"
//	"github.com/invopop/gobl/currency"
//	"github.com/invopop/gobl/l10n"
//	"github.com/invopop/gobl/num"
//	"github.com/invopop/gobl/org"
//	"github.com/invopop/gobl/tax"
//)
//
//// Invoice is the primary input for your API.
//// It is a flattened, developer-friendly version of a GOBL bill.Invoice.
//type Invoice struct {
//	// --- Header ---
//	Type   string `json:"type" default:"standard" enum:"standard,proforma,corrective,credit-note,debit-note" example:"standard" doc:"The legal nature of the document"`
//	Series string `json:"series,omitempty" example:"2026" doc:"Optional alphanumeric prefix"`
//	Code   string `json:"code" example:"INV-001" doc:"Unique sequential identifier"`
//
//	// --- Dates & Currency ---
//	IssueDate     string `json:"issue_date" format:"date" example:"2026-01-24" doc:"Legal date of issue"`
//	OperationDate string `json:"op_date,omitempty" format:"date" example:"2026-01-20" doc:"Date of actual service delivery"`
//	Currency      string `json:"currency" default:"EUR" example:"EUR" doc:"ISO 4217 three-letter currency code"`
//
//	// --- Parties ---
//	Supplier *Party `json:"supplier" doc:"The entity supplying the goods/services"`
//	Customer *Party `json:"customer,omitempty" doc:"The entity receiving the goods/services"`
//
//	// --- Delivery & Payment ---
//	Lines     []*LineItem `json:"lines" doc:"Itemized list of products or services"`
//	Discounts []*Discount `json:"discounts,omitempty" doc:"Global discounts applied to the total"`
//	Charges   []*Charge   `json:"charges,omitempty" doc:"Global charges (e.g., shipping) applied to the total"`
//	Payment   *Payment    `json:"payment,omitempty" doc:"Payment details for Girocode/SEPA"`
//
//	// --- Meta ---
//	Notes []*Note           `json:"notes,omitempty" doc:"Public notes or legal disclaimers"`
//	Meta  map[string]string `json:"meta,omitempty" example:"{\"internal_id\": \"67890\"}" doc:"Custom internal tracking data"`
//}
//
//type Party struct {
//	Name       string            `json:"name" example:"Acme Corp GmbH" doc:"Legal name of the entity"`
//	VatID      string            `json:"vat_id,omitempty" example:"DE123456789" doc:"EU VAT ID"`
//	Identities map[string]string `json:"identities,omitempty" example:"{\"HRB\": \"123456\"}" doc:"Regional IDs (e.g., SIREN, Steuernummer)"`
//
//	Street      string `json:"street,omitempty" example:"Hauptstraße 12"`
//	City        string `json:"city,omitempty" example:"Berlin"`
//	Region      string `json:"region,omitempty" example:"Berlin" doc:"State or Province"`
//	PostalCode  string `json:"postal_code,omitempty" example:"10115"`
//	CountryCode string `json:"country_code,omitempty" example:"DE" doc:"ISO 3166-1 alpha-2 code" min:"2" max:"2"`
//}
//
//type LineItem struct {
//	Description string      `json:"description" example:"API Integration Services"`
//	Quantity    int64       `json:"quantity" default:"1" example:"1"`
//	UnitPrice   int64       `json:"unit_price" example:"12500" doc:"Price in cents"`
//	TaxRate     int64       `json:"tax_rate" default:"1900" example:"1900" doc:"VAT rate in basis points (1900 = 19%)"`
//	Discounts   []*Discount `json:"discounts,omitempty"`
//}
//
//type Discount struct {
//	Percent string `json:"percent,omitempty" example:"10.0" doc:"Percentage as string"`
//	Amount  int64  `json:"amount,omitempty" example:"500" doc:"Fixed amount in cents"`
//	Reason  string `json:"reason,omitempty" example:"Early Bird Discount"`
//}
//
//type Charge struct {
//	Percent string `json:"percent,omitempty" example:"2.5"`
//	Amount  int64  `json:"amount,omitempty" example:"1500" doc:"Amount in cents"`
//	Reason  string `json:"reason,omitempty" example:"Shipping and Handling"`
//}
//
//type Payment struct {
//	DueDate  string `json:"due_date,omitempty" format:"date" example:"2026-02-07"`
//	IBAN     string `json:"iban,omitempty" example:"DE89370400440532013000"`
//	BIC      string `json:"bic,omitempty" example:"PBNKDEFF"`
//	BankName string `json:"bank_name,omitempty" example:"Deutsche Bank"`
//}
//
//type Note struct {
//	Key  string `json:"key,omitempty" example:"legal" doc:"Note category"`
//	Text string `json:"text" example:"Tax exempt according to §19 UStG." doc:"Content"`
//}
//
//// MapToGobl transforms the ephemeral eInvoiceAPI struct into a valid GOBL bill.Invoice.
//func MapToGobl(input *Invoice) (*bill.Invoice, error) {
//	inv := &bill.Invoice{
//		// --- Internal ---
//		Addons: tax.WithAddons(facturx.V1, zugferd.V2, xrechnung.V3),
//
//		// --- Header ---
//		Type:   cbc.Key(input.Type),
//		Series: cbc.Code(input.Series),
//		Code:   cbc.Code(input.Code),
//
//		// --- Dates & Currency ---
//		IssueDate:     *parseDate(input.IssueDate),
//		OperationDate: parseDate(input.OperationDate),
//		Currency:      currency.Code(input.Currency),
//
//		// --- Parties ---
//		Supplier: mapPartyToGobl(input.Supplier),
//		Customer: mapPartyToGobl(input.Customer),
//
//		// --- Delivery & Payment ---
//		Lines:     []*bill.Line{},
//		Discounts: []*bill.Discount{},
//		Charges:   []*bill.Charge{},
//		Payment:   &bill.PaymentDetails{},
//
//		// --- Meta ---
//		Notes: []*org.Note{},
//		Meta:  cbc.Meta{},
//	}
//	err := inv.Calculate()
//	if err != nil {
//		return nil, err
//	}
//	err = inv.Validate()
//	if err != nil {
//		return nil, err
//	}
//	return inv, nil
//}
//
//func mapPartyToGobl(p *Party) *org.Party {
//	if p == nil {
//		return nil
//	}
//	res := &org.Party{
//		Name: p.Name,
//	}
//	if p.VatID != "" {
//		res.TaxID = &tax.Identity{
//			Country: l10n.TaxCountryCode(p.CountryCode),
//			Code:    cbc.Code(p.VatID),
//		}
//	}
//	if p.Street != "" || p.City != "" {
//		res.Addresses = []*org.Address{
//			{
//				Street:   p.Street,
//				Locality: p.City,
//				Region:   p.Region,
//				Code:     cbc.Code(p.PostalCode),
//				Country:  l10n.ISOCountryCode(p.CountryCode),
//			},
//		}
//	}
//	return res
//}
//
//func mapLineItemToGobl(lineItems []*LineItem) []*bill.Line {
//	var lines []*bill.Line
//	for idx, line := range lineItems {
//		rate := num.MakePercentage(line.TaxRate, 4)
//		lines = append(lines, &bill.Line{
//			Index:    idx + 1,
//			Quantity: num.MakeAmount(line.Quantity, 0),
//			Item: &org.Item{
//				Description: line.Description,
//			},
//			Taxes: tax.Set{
//				{
//					Category: tax.CategoryVAT,
//					Percent:  &rate,
//				},
//			},
//		})
//	}
//	return lines
//}
//
//func mapLineItemToGobl2(lineItems []*LineItem) []*bill.Line {
//	var lines []*bill.Line
//	for idx, item := range lineItems {
//		rate := num.MakePercentage(item.TaxRate, 4)
//		line := &bill.Line{
//			Index:    idx + 1,
//			Quantity: num.MakeAmount(item.Quantity, 0),
//			Item: &org.Item{
//				Description: item.Description,
//				Price:       num.NewAmount(item.UnitPrice, 2),
//			},
//			Taxes: tax.Set{
//				{
//					Category: tax.CategoryVAT,
//					Percent:  &rate,
//				},
//			},
//		}
//		for _, val := range item.Discounts {
//			line.Discounts = append(line.Discounts, &bill.LineDiscount{
//				Reason:  val.Reason,
//				Percent: num.NewPercentage(val.Percent, 2),
//				Amount:  num.MakeAmount(val.Amount, 2), // FIX:
//			})
//		}
//		lines = append(lines, line)
//	}
//	return lines
//}
//
//func parseDate(dateStr string) *cal.Date {
//	parts := strings.Split(dateStr, "-")
//	if len(parts) != 3 {
//		return nil
//	}
//	year, err := strconv.Atoi(parts[0])
//	if err != nil {
//		return nil
//	}
//	monthInt, err := strconv.Atoi(parts[1])
//	if err != nil {
//		return nil
//	}
//	day, err := strconv.Atoi(parts[2])
//	if err != nil {
//		return nil
//	}
//	return cal.NewDate(year, time.Month(monthInt), day)
//}
