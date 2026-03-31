package middleware

import (
	"boilerplate/utils"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"strings"
)

type contextKey string

// UserIDKey is the context key used to pass the authenticated user ID to handlers.
const UserIDKey contextKey = "user_id"

func (m *Middlewares) AuthenticateJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(header, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		tokenParts := strings.Split(parts[1], ".")
		if len(tokenParts) != 3 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		jwtHeader, jwtPayload, signature := tokenParts[0], tokenParts[1], tokenParts[2]

		message := jwtHeader + "." + jwtPayload
		h := hmac.New(sha256.New, []byte(m.cnf.JwtSecretKey))
		h.Write([]byte(message))
		expectedSig := utils.Base64UrlEncode(h.Sum(nil))

		if signature != expectedSig {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		payloadBytes, err := utils.Base64UrlDecode(jwtPayload)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var payload utils.Payload
		if err = json.Unmarshal(payloadBytes, &payload); err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, payload.Sub)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
