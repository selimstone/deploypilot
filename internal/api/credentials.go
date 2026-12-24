package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	credentialAdminKey = "admin_api_key"
	credentialAgentRegistration = "agent_registration_secret"
)

type credentialRoutes struct {
	db *pgxpool.Pool
}

var credentialMutationLimiter = struct {
	sync.Mutex
	last map[string]time.Time
}{last: make(map[string]time.Time)}

func WithCredentialRoutes(db *pgxpool.Pool, next http.Handler) http.Handler {
	routes := credentialRoutes{db: db}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/credentials" && r.Method == http.MethodGet:
			routes.status(w, r)
		case r.URL.Path == "/api/v1/credentials/admin-key/rotate" && r.Method == http.MethodPost:
			routes.rotate(w, r, credentialAdminKey)
		case r.URL.Path == "/api/v1/credentials/agent-registration-secret/rotate" && r.Method == http.MethodPost:
			routes.rotate(w, r, credentialAgentRegistration)
		case r.URL.Path == "/api/v1/credentials/agent-registration-secret" && r.Method == http.MethodDelete:
			routes.revokeRegistrationSecret(w, r)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func (c credentialRoutes) status(w http.ResponseWriter, r *http.Request) {
	admin, adminSource := credentialStatus(r, c.db, credentialAdminKey)
	registration, registrationSource := credentialStatus(r, c.db, credentialAgentRegistration)
	writeAgentJSON(w, http.StatusOK, map[string]any{
		"admin_key": map[string]any{"configured": admin, "source": adminSource, "rotatable": true},
		"agent_registration_secret": map[string]any{"configured": registration, "source": registrationSource, "rotatable": true},
	})
}

func credentialStatus(r *http.Request, db *pgxpool.Pool, kind string) (bool, string) {
	var revoked pgtype.Timestamptz
	err := db.QueryRow(r.Context(), "SELECT revoked_at FROM workspace_credentials WHERE credential_type=$1", kind).Scan(&revoked)
	if err == nil {
		return !revoked.Valid, "dashboard"
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, "unavailable"
	}
	return true, "environment"
}


func generateWorkspaceCredential(kind string) (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	prefix := "dp_admin_"
	if kind == credentialAgentRegistration {
		prefix = "dp_register_"
	}
	value := prefix + base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(value))
	return value, hex.EncodeToString(sum[:]), nil
}

func (c credentialRoutes) rotate(w http.ResponseWriter, r *http.Request, kind string) {
	if !allowCredentialMutation(r, kind) {
		writeAgentErr(w, http.StatusTooManyRequests, "rate_limited", "Please wait before rotating this credential again")
		return
	}
	value, hash, err := generateWorkspaceCredential(kind)
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "internal_error", "Could not generate credential")
		return
	}
	_, err := c.db.Exec(r.Context(), `
		INSERT INTO workspace_credentials(credential_type, secret_hash, revoked_at, created_at, updated_at)
		VALUES($1, $2, NULL, NOW(), NOW())
		ON CONFLICT(credential_type) DO UPDATE
		SET secret_hash=EXCLUDED.secret_hash, revoked_at=NULL, updated_at=NOW()
	`, kind, hash)
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not save credential")
		return
	}
	writeAgentJSON(w, http.StatusCreated, map[string]any{
		"type": kind,
		"credential": value,
		"created_at": time.Now().UTC(),
		"message": "Copy this value now. It will not be shown again.",
	})
}

func (c credentialRoutes) revokeRegistrationSecret(w http.ResponseWriter, r *http.Request) {
	if !allowCredentialMutation(r, credentialAgentRegistration) {
		writeAgentErr(w, http.StatusTooManyRequests, "rate_limited", "Please wait before changing this credential again")
		return
	}
	_, err := c.db.Exec(r.Context(), `
		INSERT INTO workspace_credentials(credential_type, secret_hash, revoked_at, created_at, updated_at)
		VALUES($1, $2, NOW(), NOW(), NOW())
		ON CONFLICT(credential_type) DO UPDATE SET revoked_at=NOW(), updated_at=NOW()
	`, credentialAgentRegistration, strings.Repeat("0", 64))
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not revoke registration secret")
		return
	}
	writeAgentJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func allowCredentialMutation(r *http.Request, kind string) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	key := kind + ":" + host
	now := time.Now()
	credentialMutationLimiter.Lock()
	defer credentialMutationLimiter.Unlock()
	if last, ok := credentialMutationLimiter.last[key]; ok && now.Sub(last) < 30*time.Second {
		return false
	}
	credentialMutationLimiter.last[key] = now
	return true
}

func credentialMatches(ctx context.Context, db *pgxpool.Pool, kind, provided, bootstrap string) bool {
	if strings.TrimSpace(provided) == "" {
		return false
	}
	var stored string
	var revoked pgtype.Timestamptz
	err := db.QueryRow(ctx, "SELECT secret_hash, revoked_at FROM workspace_credentials WHERE credential_type=$1", kind).Scan(&stored, &revoked)
	if err == nil {
		if revoked.Valid {
			return false
		}
		sum := sha256.Sum256([]byte(provided))
		actual := hex.EncodeToString(sum[:])
		return secureSecretEqual(actual, stored)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	return secureSecretEqual(provided, bootstrap)
}
