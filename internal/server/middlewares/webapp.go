package middlewares

import (
	"app/internal/account"
	"app/internal/config"
	"app/internal/server/api"
	"app/internal/server/session"
	"app/pkg/jsonutils"

	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func NotAuth() api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, err := session.GetCookieValue(r)
			if err != nil && !errors.Is(err, http.ErrNoCookie) {
				jsonutils.EncodeResponse(w, r, http.StatusUnauthorized, api.ErrDefaultResponse{Msg: "Unauthorized."})
				return
			}
			session.DeleteCookie(w)
			next.ServeHTTP(w, r)
		})
	}
}

func IsAuth(srv *account.Service) api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessID, err := session.GetCookieValue(r)
			if err != nil {
				jsonutils.EncodeResponse(w, r, http.StatusUnauthorized, api.ErrDefaultResponse{Msg: "Unauthorized."})
				return
			}
			sess, err := srv.ValidateSession(r.Context(), sessID)
			if err != nil {
				jsonutils.EncodeResponse(w, r, http.StatusUnauthorized, api.ErrDefaultResponse{Msg: "Unauthorized."})
				return
			}
			ctx := session.SetContext(r.Context(), sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func IsMember(srv *account.Service) api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := session.GetContext(r.Context())
			if err != nil {
				jsonutils.EncodeResponse(w, r, http.StatusInternalServerError, api.ErrDefaultResponse{Msg: "Internal server error."})
				return
			}
			workspaceID := r.PathValue("workspaceID")
			err = srv.ValidateWorkspace(r.Context(), sess.UserID, workspaceID)
			if err != nil {
				jsonutils.EncodeResponse(w, r, http.StatusForbidden, api.ErrDefaultResponse{Msg: "Forbidden."})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Cors() api.Middleware {
	return func(next http.Handler) http.Handler {
		var needCors = func(path string) bool {
			switch {
			case strings.HasPrefix(path, "/web/"),
				strings.HasPrefix(path, "/openapi"),
				strings.HasPrefix(path, "/schemas"):
				return true
			default:
				return false
			}
		}
		maxAge := ""
		if config.App.IsProd {
			maxAge = "86400"
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if needCors(r.URL.Path) {
				w.Header().Set("Access-Control-Allow-Origin", config.App.AppDomain)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Max-Age", maxAge)
				w.Header().Set("Vary", "Origin")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Logging() api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			slog.Info("Request log",
				//slog.Any("id", r.Context().Value("request-id")),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("addr", r.RemoteAddr),
				slog.Duration("time", time.Since(start)),
			)
		})
	}
}

func RecoverMiddleware() api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					slog.Error("[PANIC]", slog.Any("recover", rec))
					//errorHandler(w, r, nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
