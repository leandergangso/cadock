package api

import (
	"log/slog"
	"net/http"

	"app/pkg/jsonutils"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err != nil {
		slog.Error("request failed",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("error", err.Error()),
		)
		err := jsonutils.EncodeResponse(w, r, http.StatusInternalServerError, ErrDefaultResponse{Msg: "Internal server error."})
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}
}

type Middleware func(next http.Handler) http.Handler

func Handle(mux *http.ServeMux, method, path string, handler Handler, mws ...Middleware) {
	var final http.Handler = handler
	for i := len(mws) - 1; i >= 0; i-- {
		final = mws[i](final)
	}
	mux.Handle(method+" "+path, final)
}

func GroupMux(mux *http.ServeMux, mws ...Middleware) func(method, path string, handler Handler) {
	return func(method, path string, handler Handler) {
		Handle(mux, method, path, handler, mws...)
	}
}
