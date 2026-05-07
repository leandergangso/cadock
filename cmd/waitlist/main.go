package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

func main() {
	err := run()
	if err != nil {
		slog.Error("running app", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	db, err := setupDB()
	if err != nil {
		slog.Error("db setup", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /subscribe", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Email string `json:"email"`
		}
		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if payload.Email == "" || !strings.Contains(payload.Email, "@") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		query := `INSERT INTO waitlist (email) VALUES (?) ON CONFLICT(email) DO NOTHING`
		_, err = db.ExecContext(r.Context(), query, payload.Email)
		if err != nil {
			slog.Error("db insert", "email", payload.Email, "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /up", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	var CORS = func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "https://einvoiceapi.eu")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	slog.Info("listening and serving", slog.String("port", ":8080"))
	err = http.ListenAndServe(":8080", CORS(mux))
	if err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}

func setupDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "/app/data/waitlist.db")
	if err != nil {
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS waitlist (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		contacted BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(query)
	return db, err
}
