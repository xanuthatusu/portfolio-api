package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/mail"

	"golang.org/x/crypto/bcrypt"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/sqlc"
)

func writeError(logger *slog.Logger, w http.ResponseWriter, err error, message string, status int) {
	if err != nil {
		logger.Error(message, "error", err, "status", status)
	} else {
		logger.Error(message, "status", status)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": status,
		"error":  message,
	})
}

func addRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
	config *config.Config,
	queries *sqlc.Queries,
) {
	logger.Info("adding routes")
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeError(logger, w, err, "error reading body", http.StatusInternalServerError)
				return
			}

			var user sqlc.CreateUserParams
			err = json.Unmarshal(body, &user)
			if err != nil {
				writeError(logger, w, err, "error unmarshaling body", http.StatusBadRequest)
				return
			}

			if user.Email == "" || user.PasswordHash == "" {
				writeError(logger, w, nil, "email and password are required", http.StatusBadRequest)
				return
			}

			if _, err := mail.ParseAddress(user.Email); err != nil {
				writeError(logger, w, err, "invalid email address", http.StatusBadRequest)
				return
			}

			if len(user.PasswordHash) < 8 {
				writeError(logger, w, nil, "password must be at least 8 characters long", http.StatusBadRequest)
				return
			}

			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
			if err != nil {
				writeError(logger, w, err, "error hashing password", http.StatusInternalServerError)
				return
			}

			user.PasswordHash = string(hashedPassword)

			userRow, err := queries.CreateUser(r.Context(), user)
			if err != nil {
				writeError(logger, w, err, "error creating user", http.StatusInternalServerError)
				return
			}

			json.NewEncoder(w).Encode(userRow)
		}
	})
}
