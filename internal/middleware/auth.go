package middleware

import (
	"bookapi/internal/auth"
	"context"
	"net/http"
	"strings"
)

// contextKey adalah tipe khusus buat key di context, BUKAN string biasa.
// Ini best practice di Go: pakai tipe kustom biar nggak ada risiko
// key-nya "bentrok" tanpa sengaja sama context key dari package lain
// yang kebetulan pakai string yang sama.
type contextKey string

const usernameContextKey contextKey = "username"

// Auth adalah middleware yang ngecek header Authorization sebelum
// request diteruskan ke handler asli.
func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func (next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
				return
			}

			// Header formatnya "Bearer <token>", kita ambil bagian token-nya aja.
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid Authorization header", http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]

			claims, err := auth.ValidateToken(tokenString, jwtSecret)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// Simpan username ke context, biar handler di belakangnya
			// bisa akses "siapa yang lagi login" kalau perlu.
			ctx := context.WithValue(r.Context(), usernameContextKey, claims.Username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}