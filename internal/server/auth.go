package server

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/xanuthatusu/portfolio-api/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func requireAuth(logger *slog.Logger, config *config.Config, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			writeError(logger, w, nil, "unauthorized", http.StatusUnauthorized)
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JwtSecret), nil
		})
		if err != nil {
			writeError(logger, w, err, "unauthorized", http.StatusUnauthorized)
			return
		}

		if !token.Valid {
			writeError(logger, w, nil, "unauthorized", http.StatusUnauthorized)
			return
		}

		claims := &jwt.RegisteredClaims{}
		parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.JwtSecret), nil
		})
		if err != nil {
			writeError(logger, w, err, "unauthorized", http.StatusUnauthorized)
			return
		}

		if !parsedToken.Valid {
			writeError(logger, w, nil, "unauthorized", http.StatusUnauthorized)
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			writeError(logger, w, err, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "user_id", userID)
		r = r.WithContext(ctx)

		next(w, r)
	}
}
