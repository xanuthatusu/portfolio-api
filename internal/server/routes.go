package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/xanuthatusu/portfolio-api/internal/config"
)

type notesStore struct {
}

func addRoutes(
	mux *http.ServeMux,
	logger *slog.Logger,
	config *config.Config,
	notesStore *notesStore,
) {
	logger.Info("adding routes")
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
}
