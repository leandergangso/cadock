package invoice

import (
	"context"
)

type InvoiceInput struct {
	Accept string       `header:"Accept,omitempty" default:"application/pdf" enum:"application/pdf,application/xml" doc:"What output to be generated"`
	Body   *InvoiceBody `doc:"The GOBL containing the invoice data"`
}

type InvoiceBody struct {
	Config  *InvoiceConfig `json:"config" doc:"Rendering and branding preferences"`
	Invoice *Invoice       `json:"invoice" doc:"The legal invoice content"`
	//Metadata map[string]string `json:"metadata,omitempty" example:"{\"key\":\"value\"}" doc:"Custom key-value pairs for your own tracking"`
}

type InvoiceConfig struct {
	Template string `json:"template,omitempty" default:"modern" enum:"modern,classic,minimal" doc:"The design layout to use"`
	Language string `json:"language,omitempty" default:"en" enum:"en,de,fr" doc:"ISO 639-1 language code for labels"`
	Color    string `json:"color,omitempty" example:"#2563eb" doc:"Primary brand color in Hex"`
	Logo     string `json:"logo,omitempty" doc:"Public URL or Data URI (base64) of the logo"`
	//GiroCode bools `json:"girocode,omitempty" default:"false" doc:"Add QiroCode to the final invoice"` // require iban and amount
	//LanguageOverwrite map[string]string `json:"language_overwrite,omitempty" default:"{}" doc:"Overwrite the default template label texts"`
	//Draft      *bool   `json:"draft,omitempty" default:"false" doc:"If true, adds a 'DRAFT' watermark and skips XML embedding"`
}

type InvoiceOutput struct {
	ContentDisposition string         `header:"Content-Disposition" example:"attachment; filename=\"invoice-2026-001.pdf\"" doc:"Specifies the filename and whether the PDF should be displayed inline or downloaded as an attachemnt"`
	ContentType        string         `header:"Content-Type,omitempty" default:"application/pdf" enum:"application/pdf,application/xml" doc:"The MIME type of the generated content"`
	Body               *InvoiceResult `doc:"Generated content"`
}

type InvoiceResult struct {
	PDFBase64 string
}

func GenerateInvoice(srv *Service) func(context.Context, *InvoiceInput) (*InvoiceOutput, error) {
	return func(ctx context.Context, input *InvoiceInput) (*InvoiceOutput, error) {
		//inv, err := MapToGobl(input.Body.Invoice)
		//if err != nil {
		//	slog.Error("map Body.Invoice to bill.Invoice", slog.String("error", err.Error()))
		//	//return nil, &huma.ErrorModel{
		//	//	Status: http.StatusUnprocessableEntity,
		//	//	Title:  http.StatusText(http.StatusUnprocessableEntity),
		//	//	Detail: "some message",
		//	//	Errors: []*huma.ErrorDetail{
		//	//		{
		//	//			Message:  "details message",
		//	//			Location: "location",
		//	//			Value:    "value details",
		//	//		},
		//	//	},
		//	//}
		//	return nil, huma.Error422UnprocessableEntity("insert invoice in envelope", &huma.ErrorDetail{
		//		Message: err.Error(),
		//		//Location: "",
		//		//Value:    input.Body.Invoice,
		//	})
		//}

		//goblEnv := gobl.NewEnvelope()
		//err = goblEnv.Insert(inv)
		//if err != nil {
		//	slog.Error("insert invoice to envelope", slog.String("error", err.Error()))
		//	return nil, huma.Error422UnprocessableEntity("insert invoice in envelope", err)
		//}
		//err = goblEnv.ValidateWithContext(ctx)
		//if err != nil {
		//	slog.Error("validate envelope", slog.String("error", err.Error()))
		//	// FIX:
		//	//"message": "validation: (doc: (lines: (0: is required.); notes: (0: is required.); supplier: (name: cannot be blank.).).)."
		//	return nil, huma.Error422UnprocessableEntity("validate invoice", &huma.ErrorDetail{
		//		Message:  err.Error(),
		//		Location: "generate this based on GOBL error...",
		//		Value:    goblEnv,
		//	})
		//	//return nil, huma.Error422UnprocessableEntity("Validation failed", err)
		//}
		//doc, err := cii.ConvertInvoice(goblEnv, cii.WithContext(cii.ContextFacturXV1))
		//if err != nil {
		//	slog.Error("convert envelope to factur-x", slog.String("error", err.Error()))
		//	return nil, huma.Error422UnprocessableEntity("convert envelope to factur-x invoice", err)
		//}
		//b, err := doc.Bytes()
		//if err != nil {
		//	slog.Error("get XML from document", slog.String("error", err.Error()))
		//	return nil, huma.Error500InternalServerError("convert invoice to bytes", err)
		//}

		//// NOTE:
		//// require url or base64 for img
		//// store images in DB as BYTEA - GeneratePDF(ctx, dataByte, xmlByte, WithTemplate("design"), WithLogo(imgByte))
		//b, err = typst.GeneratePDF(ctx, nil, b, input.Body.Config.Template)
		//if err != nil {
		//	slog.Error("generate PDF", slog.String("error", err.Error()))
		//	return nil, huma.Error500InternalServerError("generate PDF", err)
		//}

		//// TODO: log generation into DB (move logic to service pkg)
		//// ? use defer to enure the 'transaction' is commited and setting correct status: success|failed

		//return &InvoiceOutput{
		//	ContentDisposition: fmt.Sprintf("attachment; filename=\"einvoice-%s.pdf\";", input.Body.Invoice.Code),
		//	ContentType:        "application/pdf",
		//	Body: &InvoiceResult{
		//		PDFBase64: string(b),
		//	},
		//}, nil

		return &InvoiceOutput{}, nil
	}
}
