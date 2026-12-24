package config

import "testing"

func setRequiredConfig(t *testing.T) {
	t.Helper()
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://deploypilot:test@localhost:5432/deploypilot?sslmode=disable")
	t.Setenv("ADMIN_API_KEY", "config-unit-test-admin-key-with-more-than-32-bytes")
	t.Setenv("AGENT_REGISTRATION_SECRET", "config-unit-test-registration-secret-with-32-bytes")
	t.Setenv("DASHBOARD_ORIGINS", "https://dashboard.example.test,http://localhost:5173")
	t.Setenv("GITHUB_APP_ID", "")
	t.Setenv("GITHUB_APP_PRIVATE_KEY_BASE64", "")
	t.Setenv("GITHUB_APP_SLUG", "")
}

func TestGitHubAppConfigurationIsOptional(t *testing.T) {
	setRequiredConfig(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() with GitHub App disabled: %v", err)
	}
	if cfg.GitHubAppID != "" || cfg.GitHubAppPrivateKeyBase64 != "" {
		t.Fatalf("GitHub App should be disabled when both credentials are empty: %+v", cfg)
	}
	if cfg.GitHubAppSlug != "deploypilotv22" {
		t.Fatalf("default GitHub App slug = %q, want deploypilotv22", cfg.GitHubAppSlug)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("AllowedOrigins = %#v, want two configured origins", cfg.AllowedOrigins)
	}
}

func TestGitHubAppCredentialsMustBeConfiguredTogether(t *testing.T) {
	setRequiredConfig(t)
	t.Setenv("GITHUB_APP_ID", "123456")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an App ID without its private key")
	}

	setRequiredConfig(t)
	t.Setenv("GITHUB_APP_PRIVATE_KEY_BASE64", "c29tZS1wZW0=")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted an App private key without its App ID")
	}
}

func TestGitHubAppConfigurationAccepted(t *testing.T) {
	setRequiredConfig(t)
	t.Setenv("GITHUB_APP_ID", "123456")
	t.Setenv("GITHUB_APP_PRIVATE_KEY_BASE64", "YmFzZTY0LWVuY29kZWQtcGVt")
	t.Setenv("GITHUB_APP_SLUG", "deploypilotv22")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() with complete GitHub App configuration: %v", err)
	}
	if cfg.GitHubAppID != "123456" || cfg.GitHubAppPrivateKeyBase64 == "" || cfg.GitHubAppSlug != "deploypilotv22" {
		t.Fatalf("unexpected GitHub App configuration: %+v", cfg)
	}
}


func TestAgentRegistrationSecretIsOptional(t *testing.T) {
	setRequiredConfig(t)
	t.Setenv("AGENT_REGISTRATION_SECRET", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() without bootstrap registration secret: %v", err)
	}
	if cfg.AgentRegistrationSecret != "" {
		t.Fatalf("AgentRegistrationSecret = %q, want empty", cfg.AgentRegistrationSecret)
	}
}

func TestAgentRegistrationSecretMustBeStrongWhenSet(t *testing.T) {
	setRequiredConfig(t)
	t.Setenv("AGENT_REGISTRATION_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a short bootstrap registration secret")
	}
}
