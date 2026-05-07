package invoice

import (
	"time"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
)

// required fields:
// supplier (w/tax_id), issue_date, code, lines (w/item,quantity,taces), customer

// optional fields:
// discounts, charges, payment, delivery, notes

// advanced fields (optional):
// addons, meta, complements

// invoice types:
// standard (default) - commerical invoice (UNCL1001 code 380)
// credit-note - to cancel or reduce a previous invoice (UNCL1001 code 381)
// debit-note - to increase the amount of a previous invoice (UNCL1001 code 383)
// pro-forma - not a legal tax document, used for customs/quites (UNCL1001 code 325)

type Invoice struct {
	Type      string         `json:"type" enum:"standard,credit-note,debit-note,pro-forma"`
	Code      string         `json:"code"`
	IssueDate string         `json:"issue_date"`
	Currency  string         `json:"currency"`
	Supplier  Party          `json:"supplier"`
	Customer  Party          `json:"customer"`
	Lines     []Line         `json:"lines"`
	Discounts []Discount     `json:"discounts,omitempty"`
	Payment   PaymentDetails `json:"payment,omitempty"`
}

type Party struct {
	TaxID TaxIdentity `json:"tax_id"`
	Name  string      `json:"name"`
}

type TaxIdentity struct {
	Country string `json:"country"`
	Code    string `json:"code"`
}

type Line struct {
	Quantity int64 `json:"quantity"`
	Item     Item  `json:"item"`
	Taxes    []Tax `json:"taxes"`
}

type Item struct {
	Name  string `json:"name"`
	Price string `json:"price"`
}

type Tax struct {
	Cat  string `json:"cat"`
	Rate string `json:"rate"`
}

type Discount struct {
	Key     string `json:"key,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Percent int64  `json:"percent,omitempty"`
	Amount  int64  `json:"amount,omitempty"`
}

type PaymentDetails struct {
	// terms
	DueDate     string `json:"due_date" doc:"Set of dates for agreed payments"`
	DueDateNote string `json:"due_note,omitempty" doc:"Other details to take into account for the due date"`
	TermsNote   string `json:"terms_note,omitempty" doc:"Optional description of the conditions for payment"`
	// instructions
	Detail          string `json:"detail,omitempty" doc:"Optional text description of the payment method"`
	Ref             string `json:"ref,omitempty" doc:"Remittance information or concept, a code value used to link the payment with the invoice"`
	IBAN            string `json:"iban" doc:"International Bank Account Number"`
	BIC             string `json:"bic" doc:"Bank Identifier Code used for international transfers"`
	Number          string `json:"account_number" doc:"Account number, if IBAN not available"`
	BankName        string `json:"bank_name" doc:"Name of the bank"`
	InstructionNote string `json:"instruction_note,omitempty" doc:"Any additional instructions that may be required to make the payment"`
}

// Assume your custom struct is named Invoice (as above)
func MapToBillInvoice(inv *Invoice) *bill.Invoice {
	issueDate, err := stringToTime(inv.IssueDate)
	if err != nil {
		return nil // FIX:
	}
	return &bill.Invoice{
		Identify:  uuid.IdentifyV7(),
		Type:      cbc.Key(inv.Type),
		Code:      cbc.Code(inv.Customer.TaxID.Code),
		IssueDate: cal.MakeDate(issueDate.Year(), issueDate.Month(), issueDate.Day()),
		Currency:  currency.Code(inv.Currency),
		Supplier:  orgPartyFrom(inv.Supplier),
		Customer:  orgPartyFrom(inv.Customer),
		Lines:     billLinesFrom(inv.Lines),
		Discounts: billDiscountsFrom(inv.Discounts),
		Payment:   billPaymentDetailsFrom(inv),
		Preceding: orgDocumentRefFrom(),
		Tax: &bill.Tax{
			PricesInclude: cbc.Code(tax.RoundingRulePrecise),
			Rounding:      tax.RoundingRulePrecise,
		},
		//Charges: nil, // my target audience raraly need this - may support in the future
		//Delivery: nil, // my target audience raraly need this - may support in the future
		//Notes: []*org.Note{
		//	{
		//		Identify: uuid.Identify{},
		//		Key:      "",
		//		Code:     "",
		//		Src:      "",
		//		Text:     "",
		//		Meta:     cbc.Meta{},
		//		Ext:      tax.Extensions{},
		//	},
		//},
	}
}

func orgPartyFrom(p Party) *org.Party {
	return &org.Party{
		Name:  p.Name,
		TaxID: taxIdentityFrom(p.TaxID),
	}
}

func taxIdentityFrom(t TaxIdentity) *tax.Identity {
	return &tax.Identity{
		Scheme:  tax.CategoryVAT, // option to specify later
		Country: l10n.TaxCountryCode(t.Country),
		Code:    cbc.Code(t.Code),
	}
}

func billLinesFrom(lines []Line) []*bill.Line {
	var result []*bill.Line
	for _, l := range lines {
		result = append(result, &bill.Line{
			Quantity: num.MakeAmount(l.Quantity, 2),
			Item:     billItemFrom(l.Item),
			Taxes:    billTaxesFrom(l.Taxes),
		})
	}
	return result
}

func billItemFrom(i Item) *org.Item {
	// FIX:
	return &org.Item{
		Identify:    uuid.Identify{},
		Ref:         "",
		Key:         "",
		Name:        "",
		Identities:  []*org.Identity{},
		Description: "",
		Images:      []*org.Image{},
		Currency:    "",
		Price:       &num.Amount{},
		AltPrices:   []*currency.Amount{},
		Unit:        "",
		Origin:      "",
		Ext:         tax.Extensions{},
		Meta:        cbc.Meta{},
	}
}

func billTaxesFrom(taxes []Tax) tax.Set {
	var set []*tax.Combo
	for _, t := range taxes {
		set = append(set, &tax.Combo{
			Category: cbc.Code(t.Cat),
			//Country:   "",
			//Key:       "",
			Rate: cbc.Key(t.Rate),
			//Percent:   &num.Percentage{},
			//Surcharge: &num.Percentage{},
		})
	}
	return set
}

func billDiscountsFrom(discounts []Discount) []*bill.Discount {
	var result []*bill.Discount
	for _, d := range discounts {
		result = append(result, &bill.Discount{
			Key:     cbc.Key(d.Key),
			Reason:  d.Reason,
			Percent: num.NewPercentage(d.Percent, 2),
			Amount:  num.MakeAmount(d.Amount, 2),
		})
	}
	return result
}

func billPaymentDetailsFrom(inv *Invoice) *bill.PaymentDetails {
	p := inv.Payment
	dueDate, err := stringToTime(p.DueDate)
	if err != nil {
		return nil // FIX:
	}
	return &bill.PaymentDetails{
		Terms: &pay.Terms{
			Key: pay.TermKeyDueDate,
			DueDates: []*pay.DueDate{
				{
					Date:   cal.NewDate(dueDate.Year(), dueDate.Month(), dueDate.Day()),
					Notes:  "",
					Amount: num.MakeAmount(0, 0), // FIX:
					//Percent:  &num.Percentage{},
					Currency: currency.Code(inv.Currency),
				},
			}, // FIX: p.DueDate
			Notes: p.TermsNote,
		},
		Instructions: &pay.Instructions{
			Key:    pay.MeansKeyCreditTransfer,
			Detail: p.Detail,
			Ref:    cbc.Code(p.Ref),
			Notes:  p.InstructionNote,
			CreditTransfer: []*pay.CreditTransfer{
				{
					IBAN:   p.IBAN,
					BIC:    p.BIC,
					Number: p.Number,
					Name:   p.BankName,
					//Branch: &org.Address{},
				},
			},
		},
	}
}

// required for type credit-note
func orgDocumentRefFrom() []*org.DocumentRef {
	// TODO:
	return nil
}

func stringToTime(s string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, s)
	return t, err
}
