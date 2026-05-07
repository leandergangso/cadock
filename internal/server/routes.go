package server

import (
	"fmt"
	"net/http"
	"time"

	"app/internal/account"
	"app/internal/billing"
	"app/internal/config"
	"app/internal/invoice"
	"app/internal/server/api"
	"app/internal/server/middlewares"
	"app/internal/workspace"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

var APIVersion string = time.Now().Format(time.DateOnly)

type Services struct {
	Account   *account.Service
	Billing   *billing.Service
	Invoice   *invoice.Service
	Workspace *workspace.Service
}

func RegisterRoutes(srv *Services) http.Handler {
	mux := http.NewServeMux()

	webMux := http.NewServeMux()
	mux.Handle("/web/", http.StripPrefix("/web", webMux))

	// --- openapi ---
	OpenapiRoutes(NewOpenAPI(mux), srv)

	// --- root ---
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(config.App.Name + "\n" + "see docs here: " + config.App.AppDomain + "/docs"))
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(config.App.Name + " is live"))
	})

	// --- public ---
	apiMux := api.GroupMux(webMux)
	apiMux(http.MethodPost, "/checkout", billing.GenerateCheckout(srv.Billing))
	apiMux(http.MethodPost, "/auth/signout", account.Signout(srv.Account))

	// --- auth ---
	apiMux = api.GroupMux(webMux, middlewares.NotAuth())
	apiMux(http.MethodPost, "/auth/magic/generate", account.GenerateMagicCode(srv.Account))
	apiMux(http.MethodPost, "/auth/magic/validate", account.ValidateMagicCode(srv.Account))

	// --- general ---
	apiMux = api.GroupMux(webMux, middlewares.IsAuth(srv.Account))
	apiMux(http.MethodPost, "/me", account.FindAccount(srv.Account))
	//apiMux(http.MethodGet, "/sessions", account.ListSessions(srv.Account))
	apiMux(http.MethodPost, "/portal", billing.GeneratePortal(srv.Billing))

	// --- workspace ---
	apiMux = api.GroupMux(webMux, middlewares.IsAuth(srv.Account), middlewares.IsMember(srv.Account))
	// workspace
	apiMux(http.MethodGet, "/workspaces", workspace.ListWorkspaces(srv.Workspace))
	//apiMux(http.MethodPost, "/workspaces", workspace.AddWorkspace(srv.Workspace))
	apiMux(http.MethodGet, "/workspaces/{workspaceID}", workspace.FindWorkspace(srv.Workspace))
	apiMux(http.MethodPut, "/workspaces/{workspaceID}", workspace.UpdateWorkspace(srv.Workspace))
	apiMux(http.MethodDelete, "/workspaces/{workspaceID}", workspace.DeleteWorkspace(srv.Workspace))
	// invite
	apiMux(http.MethodGet, "/workspaces/{workspaceID}/invites", workspace.ListWorkspaceInvites(srv.Workspace))
	apiMux(http.MethodPost, "/workspaces/{workspaceID}/invites", workspace.AddWorkspaceInvite(srv.Workspace))
	apiMux(http.MethodDelete, "/workspaces/{workspaceID}/invites/{inviteID}", workspace.DeleteWorkspaceInvite(srv.Workspace))
	// member
	apiMux(http.MethodGet, "/workspaces/{workspaceID}/members", workspace.ListWorkspaceMembers(srv.Workspace))
	apiMux(http.MethodPut, "/workspaces/{workspaceID}/members/{memberID}", workspace.UpdateWorkspaceMember(srv.Workspace))
	apiMux(http.MethodDelete, "/workspaces/{workspaceID}/members/{memberID}", workspace.DeleteWorkspaceMember(srv.Workspace))
	// log
	//apiMux(http.MethodGet, "/web/workspaces/{workspaceID}/logs", workspaces.ListWorkspaceLogs(srv.Workspace))
	// token
	apiMux(http.MethodGet, "/workspaces/{workspaceID}/tokens", workspace.ListWorkspaceTokens(srv.Workspace))
	apiMux(http.MethodPost, "/workspaces/{workspaceID}/tokens", workspace.AddWorkspaceTokens(srv.Workspace))
	apiMux(http.MethodDelete, "/workspaces/{workspaceID}/tokens/{tokenID}", workspace.DeleteWorkspaceTokens(srv.Workspace))
	//apiMux.Handle(http.MethodGet, "/workspaces/{workspaceID}/tokens/{tokenID}/logs", workspaces.ListWorkspaceTokenLogs(srv.Workspace))

	return middlewares.Cors()(mux)
}

func OpenapiRoutes(api huma.API, srv *Services) huma.API {
	api.UseMiddleware(middlewares.IsBearerToken(api, srv.Workspace))

	//huma.Get(api, "/workspace", workspace.GetWorkspace(srv.Workspace))
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Path:          "/invoice",
		DefaultStatus: http.StatusOK,
		MaxBodyBytes:  4 * 1024 * 1024, // 4MB limit
		Tags:          []string{"Invoice"},
		Summary:       "Generate an invoice",
		Description:   "Transform JSON data into a ZUGFeRD or Factur-X compliant PDF/A-3b file.",
		OperationID:   "generateInvoice",
	}, invoice.GenerateInvoice(srv.Invoice))
	//huma.Post(api, "/extract", invoice.ExtractInvoice(srv.Invoice))
	//huma.Post(api, "/send", invoice.SendInvoice(srv.Invoice))

	return api
}

func NewOpenAPI(mux *http.ServeMux) huma.API {
	docsPath := "/docs"
	if config.App.IsProd {
		docsPath = ""
	}
	config := huma.Config{
		OpenAPI: &huma.OpenAPI{
			OpenAPI: "3.1.0",
			Info: &huma.Info{
				Title: config.App.Name,
				//Version:        APIVersion,
				Description:    config.App.Description,
				TermsOfService: config.App.TermsURL,
				Contact: &huma.Contact{
					Name:  "Contact us",
					URL:   config.App.ContactURL,
					Email: config.App.SenderFrom,
				},
			},
			Security: []map[string][]string{{"Bearer": {}}},
			Components: &huma.Components{
				SecuritySchemes: map[string]*huma.SecurityScheme{
					"Bearer": {
						Type:        "http",
						Description: fmt.Sprintf("%s token", config.App.Name),
						Name:        "Authorization",
						In:          "header",
						Scheme:      "bearer",
					},
				},
			},
			ExternalDocs: &huma.ExternalDocs{
				URL:         config.App.DocsURL,
				Description: "Read documentation",
			},
			Servers: []*huma.Server{
				{
					URL: config.App.ApiDomain,
				},
			},
		},
		DocsPath:         docsPath,
		OpenAPIPath:      "/openapi",
		SchemasPath:      "/schemas",
		DefaultFormat:    "application/json",
		Formats:          huma.DefaultFormats,
		NoFormatFallback: false,
	}
	return humago.New(mux, config)
}
