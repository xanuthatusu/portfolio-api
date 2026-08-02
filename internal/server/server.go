package server

import (
	"log/slog"
	"net/http"

	"github.com/xanuthatusu/portfolio-api/internal/config"
	"github.com/xanuthatusu/portfolio-api/internal/sqlc"
)

func loggerMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("request received", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func NewServer(
	logger *slog.Logger,
	config *config.Config,
	queries *sqlc.Queries,
) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, logger, config, queries)

	var handler http.Handler = mux

	handler = loggerMiddleware(handler, logger)

	return handler
}
