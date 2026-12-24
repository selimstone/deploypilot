package api

import (
	"strings"
	"testing"
)

func TestGenerateWorkspaceCredential(t *testing.T) {
	admin, adminHash, err := generateWorkspaceCredential(credentialAdminKey)
	if err != nil {
		t.Fatalf("generate admin key: %v", err)
	}
	registration, registrationHash, err := generateWorkspaceCredential(credentialAgentRegistration)
	if err != nil {
		t.Fatalf("generate registration secret: %v", err)
	}
	if !strings.HasPrefix(admin, "dp_admin_") || !strings.HasPrefix(registration, "dp_register_") {
		t.Fatal("credential type prefix is missing")
	}
	if len(adminHash) != 64 || len(registrationHash) != 64 {
		t.Fatal("credential hashes must be SHA-256 hex values")
	}
	if admin == registration || adminHash == registrationHash {
		t.Fatal("independent credentials unexpectedly matched")
	}
	again, _, err := generateWorkspaceCredential(credentialAdminKey)
	if err != nil {
		t.Fatalf("generate second admin key: %v", err)
	}
	if admin == again {
		t.Fatal("cryptographic generator returned the same credential twice")
	}
}

func TestIsAgentRuntimePath(t *testing.T) {
	allowed := []string{
		"/api/v1/agents/me",
		"/api/v1/agents/tasks/claim",
		"/api/v1/agents/tasks/123e4567-e89b-12d3-a456-426614174000/start",
		"/api/v1/agents/tasks/123e4567-e89b-12d3-a456-426614174000/heartbeat",
		"/api/v1/agents/tasks/123e4567-e89b-12d3-a456-426614174000/result",
		"/api/v1/agents/tasks/123e4567-e89b-12d3-a456-426614174000/events",
		"/api/v1/agents/tasks/123e4567-e89b-12d3-a456-426614174000/github-token",
	}
	for _, path := range allowed {
		if !isAgentRuntimePath(path) {
			t.Errorf("expected Agent runtime path to bypass workspace admin auth: %s", path)
		}
	}
	protected := []string{
		"/api/v1/agents",
		"/api/v1/agents/register",
		"/api/v1/agents/123e4567-e89b-12d3-a456-426614174000",
		"/api/v1/agents/123e4567-e89b-12d3-a456-426614174000/tasks",
		"/api/v1/agents/tasks/not-a-uuid/start",
	}
	for _, path := range protected {
		if isAgentRuntimePath(path) {
			t.Errorf("workspace management path must require Admin Key: %s", path)
		}
	}
}
