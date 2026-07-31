package server

import (
	"log/slog"
	"net/http"

	"github.com/xanuthatusu/portfolio-api/internal/config"
)

func loggerMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("request received", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func NewServer(
	logger *slog.Logger,
	config *config.Config,
	notesStore *notesStore,
) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, logger, config, notesStore)

	var handler http.Handler = mux

	handler = loggerMiddleware(handler, logger)

	return handler
}
