package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"shoira/internal/auth"
)

type ctxKey string

const claimsCtxKey ctxKey = "auth_claims"

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func ParseIDParam(r *http.Request, name string) (int64, error) {
	val := r.PathValue(name)
	return strconv.ParseInt(val, 10, 64)
}

// WithCORS adds permissive CORS headers for local Svelte dev server and API clients.
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth validates the Bearer JWT token and attaches Claims to context.
func RequireAuth(jwtSecret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			WriteError(w, http.StatusUnauthorized, "Avtorizatsiya talab qilinadi")
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.ParseToken(jwtSecret, token)
		if err != nil {
			WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}
		ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
		next(w, r.WithContext(ctx))
	}
}

// RequireRoles ensures the authenticated user has one of the allowed roles.
func RequireRoles(jwtSecret string, roles []string, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(jwtSecret, func(w http.ResponseWriter, r *http.Request) {
		claims := GetClaims(r)
		for _, allowed := range roles {
			if claims.Role == allowed {
				next(w, r)
				return
			}
		}
		WriteError(w, http.StatusForbidden, "Ushbu amal uchun ruxsatingiz yo'q")
	})
}

func GetClaims(r *http.Request) *auth.Claims {
	if c, ok := r.Context().Value(claimsCtxKey).(*auth.Claims); ok {
		return c
	}
	return nil
}
