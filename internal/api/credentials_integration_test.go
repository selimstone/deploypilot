package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/selimstone/deploypilot/internal/database"
)

func TestCredentialManagementLifecycle(t *testing.T) {
	if os.Getenv("CI") != "true" {
		t.Skip("credential lifecycle integration test runs against the isolated CI PostgreSQL service only")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	_, _ = db.Exec(ctx, "DELETE FROM workspace_credentials")
	defer func() { _, _ = db.Exec(context.Background(), "DELETE FROM workspace_credentials") }()

	const bootstrapAdmin = "ci-bootstrap-admin-key-which-is-at-least-32-bytes"
	const bootstrapRegistration = "ci-bootstrap-registration-secret-at-least-32-bytes"
	handler := WithDatabaseAdminAuth(db, bootstrapAdmin,
		WithCredentialRoutes(db, bootstrapAdmin, bootstrapRegistration, http.NotFoundHandler()))

	call := func(method, path, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	unauthorized := call(http.MethodGet, "/api/v1/credentials", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthenticated credential status to be rejected, got %d", unauthorized.Code)
	}

	status := call(http.MethodGet, "/api/v1/credentials", bootstrapAdmin)
	if status.Code != http.StatusOK {
		t.Fatalf("bootstrap credential status=%d body=%s", status.Code, status.Body.String())
	}

	rotatedAdmin := call(http.MethodPost, "/api/v1/credentials/admin-key/rotate", bootstrapAdmin)
	if rotatedAdmin.Code != http.StatusCreated {
		t.Fatalf("admin key rotation status=%d body=%s", rotatedAdmin.Code, rotatedAdmin.Body.String())
	}
	var adminBody struct {
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(rotatedAdmin.Body.Bytes(), &adminBody); err != nil || adminBody.Credential == "" {
		t.Fatalf("admin key rotation did not return one-time credential: %v", err)
	}
	if rotatedAdmin.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("rotated admin key response must be marked no-store")
	}
	oldAdmin := call(http.MethodGet, "/api/v1/credentials", bootstrapAdmin)
	if oldAdmin.Code != http.StatusUnauthorized {
		t.Fatalf("bootstrap Admin Key remained valid after rotation: %d", oldAdmin.Code)
	}
	newAdmin := call(http.MethodGet, "/api/v1/credentials", adminBody.Credential)
	if newAdmin.Code != http.StatusOK {
		t.Fatalf("new Admin Key was not accepted: %d %s", newAdmin.Code, newAdmin.Body.String())
	}
	var storedHash string
	if err := db.QueryRow(ctx, "SELECT secret_hash FROM workspace_credentials WHERE credential_type=$1", credentialAdminKey).Scan(&storedHash); err != nil {
		t.Fatalf("read stored Admin Key hash: %v", err)
	}
	if storedHash == adminBody.Credential || len(storedHash) != 64 {
		t.Fatal("database must store only the SHA-256 hash, never the raw Admin Key")
	}

	rotatedRegistration := call(http.MethodPost, "/api/v1/credentials/agent-registration-secret/rotate", adminBody.Credential)
	if rotatedRegistration.Code != http.StatusCreated {
		t.Fatalf("registration secret rotation status=%d body=%s", rotatedRegistration.Code, rotatedRegistration.Body.String())
	}
	var registrationBody struct {
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(rotatedRegistration.Body.Bytes(), &registrationBody); err != nil || registrationBody.Credential == "" {
		t.Fatalf("registration secret rotation did not return one-time credential: %v", err)
	}
	if !credentialMatches(ctx, db, credentialAgentRegistration, registrationBody.Credential, bootstrapRegistration) {
		t.Fatal("new Agent Registration Secret was not accepted")
	}
	if credentialMatches(ctx, db, credentialAgentRegistration, bootstrapRegistration, bootstrapRegistration) {
		t.Fatal("old bootstrap Registration Secret remained valid after rotation")
	}
	rateLimited := call(http.MethodPost, "/api/v1/credentials/agent-registration-secret/rotate", adminBody.Credential)
	if rateLimited.Code != http.StatusTooManyRequests {
		t.Fatalf("expected shared credential rate limit, got %d", rateLimited.Code)
	}

	if _, err := db.Exec(ctx, "UPDATE workspace_credentials SET updated_at=NOW()-INTERVAL '31 seconds' WHERE credential_type=$1", credentialAgentRegistration); err != nil {
		t.Fatalf("prepare registration secret revocation: %v", err)
	}
	revoked := call(http.MethodDelete, "/api/v1/credentials/agent-registration-secret", adminBody.Credential)
	if revoked.Code != http.StatusOK {
		t.Fatalf("registration secret revoke status=%d body=%s", revoked.Code, revoked.Body.String())
	}
	if credentialMatches(ctx, db, credentialAgentRegistration, registrationBody.Credential, bootstrapRegistration) {
		t.Fatal("revoked Agent Registration Secret remained valid")
	}
	if !credentialMatches(ctx, db, credentialAdminKey, adminBody.Credential, bootstrapAdmin) {
		t.Fatal("revoking Agent Registration Secret must not affect Admin Key")
	}
}
