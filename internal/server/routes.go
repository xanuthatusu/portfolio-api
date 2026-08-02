package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/sqlc"
)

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
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				logger.Error("error reading body", "error", err)
				return
			}

			var user sqlc.CreateUserParams
			err = json.Unmarshal(body, &user)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				logger.Error("error unmarshaling body", "error", err)
				return
			}

			userRow, err := queries.CreateUser(r.Context(), user)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				logger.Error("error creating user", "error", err)
				return
			}

			json.NewEncoder(w).Encode(userRow)
		}
	})
}
