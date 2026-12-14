package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const SessionCookieName = "session"

type contextKey string

const userIDContextKey contextKey = "authenticated-user-id"

func UserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDContextKey).(string)
	return id, ok && id != ""
}

func CreateSession(ctx context.Context, pool *pgxpool.Pool, userID string, now time.Time) (string, time.Time, error) {
	randomValue := make([]byte, 32)
	if _, err := rand.Read(randomValue); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(randomValue)
	expiresAt := now.UTC().Add(12 * time.Hour)
	hash := sha256.Sum256([]byte(token))
	if _, err := pool.Exec(ctx, `INSERT INTO user_sessions (user_id, session_hash, expires_at) VALUES ($1::uuid, $2, $3)`, userID, hash[:], expiresAt); err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}

func SessionMiddleware(pool *pgxpool.Pool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if pool == nil {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" || len(cookie.Value) > 128 || strings.ContainsAny(cookie.Value, " \t\r\n") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		hash := sha256.Sum256([]byte(cookie.Value))
		var userID string
		err = pool.QueryRow(r.Context(), `SELECT user_id::text FROM user_sessions WHERE session_hash = $1 AND revoked_at IS NULL AND expires_at > now()`, hash[:]).Scan(&userID)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RevokeSession(ctx context.Context, pool *pgxpool.Pool, token string) error {
	if token == "" {
		return errors.New("session token is required")
	}
	hash := sha256.Sum256([]byte(token))
	_, err := pool.Exec(ctx, `UPDATE user_sessions SET revoked_at = now() WHERE session_hash = $1 AND revoked_at IS NULL`, hash[:])
	return err
}
