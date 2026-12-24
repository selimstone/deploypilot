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
