package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func WithAdminAuth(bootstrapSecret string, next http.Handler) http.Handler {
	return withAdminAuth(nil, bootstrapSecret, next)
}

func WithDatabaseAdminAuth(db *pgxpool.Pool, bootstrapSecret string, next http.Handler) http.Handler {
	return withAdminAuth(db, bootstrapSecret, next)
}

func withAdminAuth(db *pgxpool.Pool, bootstrapSecret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || isAgentAdminAuthExemptPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		provided := readBearerToken(r)
		valid := strings.TrimSpace(bootstrapSecret) != "" && secureSecretEqual(provided, bootstrapSecret)
		if db != nil {
			valid = credentialMatches(r.Context(), db, credentialAdminKey, provided, bootstrapSecret)
		}
		if !valid {
			if strings.TrimSpace(bootstrapSecret) == "" {
				writeError(w, http.StatusServiceUnavailable, "admin_auth_disabled", "Admin API authentication is not configured")
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized", "A valid admin bearer token is required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isAgentAdminAuthExemptPath(path string) bool {
	// Registration uses its dedicated registration secret. Runtime routes use
	// the individual Agent token, never the workspace Admin Key.
	if path == "/api/v1/agents/register" || path == "/api/v1/agents/me" || path == "/api/v1/agents/tasks/claim" {
		return true
	}
	const prefix = "/api/v1/agents/tasks/"
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(path, prefix), "/")
	if len(parts) != 2 || !validUUID(parts[0]) {
		return false
	}
	switch parts[1] {
	case "start", "heartbeat", "result", "events", "github-token":
		return true
	default:
		return false
	}
}

func WithCORS(origins []string, next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, origin := range origins {
		allowed[strings.TrimSpace(origin)] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Method == http.MethodOptions {
			if allowed[origin] && origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Registration-Secret")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		recorder := httptest.NewRecorder()
		next.ServeHTTP(recorder, r)
		for key, values := range recorder.Header() {
			if strings.EqualFold(key, "Access-Control-Allow-Origin") || strings.EqualFold(key, "Access-Control-Allow-Headers") || strings.EqualFold(key, "Access-Control-Allow-Methods") {
				continue
			}
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		if allowed[origin] && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Registration-Secret")
		w.WriteHeader(recorder.Code)
		_, _ = w.Write(recorder.Body.Bytes())
	})
}

func secureSecretEqual(a, b string) bool {
	x := sha256.Sum256([]byte(a))
	y := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func readBearerToken(r *http.Request) string {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}
