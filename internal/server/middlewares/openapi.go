package middlewares

import (
	"app/internal/config"
	"app/internal/workspace"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type HumaMiddleware func(ctx huma.Context, next func(huma.Context))

func IsBearerToken(api huma.API, srv *workspace.Service) HumaMiddleware {
	if !config.App.IsProd {
		return func(ctx huma.Context, next func(huma.Context)) {
			next(ctx) // skip check is dev
		}
	}
	return func(ctx huma.Context, next func(huma.Context)) {
		bearerToken := ctx.Header("Authorization")
		if bearerToken == "" || !strings.HasPrefix(bearerToken, "Bearer ") {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "Bearer token required")
			return
		}
		token := strings.TrimPrefix(bearerToken, "Bearer ")
		workspaceID, err := srv.ValidateBearerToken(ctx.Context(), token)
		if err != nil {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "Invalid token")
			return
		}
		ctx = huma.WithValue(ctx, "workspaceID", workspaceID) // NOTE: encapsulate this into something similar to session/ ?
		next(ctx)
	}
}
