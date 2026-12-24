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

func TestIsAgentAdminAuthExemptPath(t *testing.T) {
	const agentID = "123e4567-e89b-12d3-a456-426614174000"
	allowed := []string{
		"/api/v1/agents/register",
		"/api/v1/agents/me",
		"/api/v1/agents/tasks/claim",
		"/api/v1/agents/tasks/" + agentID + "/start",
		"/api/v1/agents/tasks/" + agentID + "/heartbeat",
		"/api/v1/agents/tasks/" + agentID + "/result",
		"/api/v1/agents/tasks/" + agentID + "/events",
		"/api/v1/agents/tasks/" + agentID + "/github-token",
	}
	for _, path := range allowed {
		if !isAgentAdminAuthExemptPath(path) {
			t.Errorf("expected Agent-specific authentication path to bypass workspace Admin Key middleware: %s", path)
		}
	}
	protected := []string{
		"/api/v1/agents",
		"/api/v1/agents/" + agentID,
		"/api/v1/agents/" + agentID + "/rename",
		"/api/v1/agents/tasks/not-a-uuid/start",
		"/api/v1/projects",
	}
	for _, path := range protected {
		if isAgentAdminAuthExemptPath(path) {
			t.Errorf("workspace management path must require Admin Key: %s", path)
		}
	}
}
