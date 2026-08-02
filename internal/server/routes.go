package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"net/netip"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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
				logger.Error("email and password are required", "user", user)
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

	mux.HandleFunc("/user/login", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeError(logger, w, err, "error reading body", http.StatusInternalServerError)
				return
			}

			var login sqlc.CreateUserParams
			err = json.Unmarshal(body, &login)
			if err != nil {
				writeError(logger, w, err, "error unmarshaling body", http.StatusBadRequest)
				return
			}

			user, err := queries.GetUserByEmail(r.Context(), login.Email)
			if err != nil {
				writeError(logger, w, err, "error getting user by email", http.StatusInternalServerError)
				return
			}

			if user.PasswordHash == "" {
				writeError(logger, w, nil, "user not found", http.StatusNotFound)
				return
			}

			if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(login.PasswordHash)); err != nil {
				writeError(logger, w, err, "invalid credentials", http.StatusUnauthorized)
				return
			}

			claims := jwt.RegisteredClaims{
				Subject:   user.UserID.String(),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			}

			token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			tokenString, err := token.SignedString([]byte(config.JwtSecret))
			if err != nil {
				writeError(logger, w, err, "error signing token", http.StatusInternalServerError)
				return
			}

			raw := make([]byte, 32)
			if _, err := rand.Read(raw); err != nil {
				writeError(logger, w, err, "error generating refresh token bytes", http.StatusInternalServerError)
				return
			}

			refreshToken := base64.StdEncoding.EncodeToString(raw)
			sum := sha256.Sum256([]byte(refreshToken))
			tokenHash := hex.EncodeToString(sum[:])

			userAgent := r.UserAgent()
			if userAgent == "" {
				userAgent = "unknown"
			}

			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				writeError(logger, w, err, "error parsing IP address", http.StatusInternalServerError)
				return
			}

			expiresAt := time.Now().Add(time.Hour * 24 * 7)

			_, err = queries.CreateRefreshToken(r.Context(), sqlc.CreateRefreshTokenParams{
				UserID:    user.UserID,
				Token:     tokenHash,
				ExpiresAt: expiresAt,
				UserAgent: userAgent,
				IpAddress: ip,
			})
			if err != nil {
				writeError(logger, w, err, "error creating refresh token", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{
				"access_token":  tokenString,
				"refresh_token": refreshToken,
				"token_type":    "Bearer",
				"expires_in":    time.Until(claims.ExpiresAt.Time).Seconds(),
			})
		}
	})

	mux.HandleFunc("/user/notes", requireAuth(logger, config, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userID := r.Context().Value("user_id").(uuid.UUID)
			notes, err := queries.ListNotesByUserID(r.Context(), userID)
			if err != nil {
				writeError(logger, w, err, "error getting notes", http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(notes)

		case http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeError(logger, w, err, "error reading body", http.StatusInternalServerError)
				return
			}

			var note sqlc.CreateNoteParams
			err = json.Unmarshal(body, &note)
			if err != nil {
				writeError(logger, w, err, "error unmarshaling body", http.StatusBadRequest)
				return
			}

			note.UserID = r.Context().Value("user_id").(uuid.UUID)

			noteRow, err := queries.CreateNote(r.Context(), note)
			if err != nil {
				writeError(logger, w, err, "error creating note", http.StatusInternalServerError)
				return
			}

			json.NewEncoder(w).Encode(noteRow)
		}
	}))
}
