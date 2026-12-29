package agent

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadConfigCreatesWorkDir(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "nested", "agent-work")
	t.Setenv("CONTROL_PLANE_URL", "http://127.0.0.1:18080")
	t.Setenv("AGENT_TOKEN", "test-agent-token")
	t.Setenv("AGENT_PUBLIC_HOST", "127.0.0.1")
	t.Setenv("AGENT_PUBLIC_BASE_URL", "")
	t.Setenv("AGENT_WORK_DIR", workDir)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.WorkDir != workDir {
		t.Fatalf("WorkDir = %q, want %q", cfg.WorkDir, workDir)
	}

	info, err := os.Stat(workDir)
	if err != nil {
		t.Fatalf("work directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("work path is not a directory: %s", workDir)
	}
	if runtime.GOOS != "windows" {
		if got := info.Mode().Perm(); got != 0o700 {
			t.Fatalf("work directory permissions = %04o, want 0700", got)
		}
	}
}

func TestLoadConfigSupportsHTTPSPublicBaseURL(t *testing.T) {
	t.Setenv("CONTROL_PLANE_URL", "https://control.example.test")
	t.Setenv("AGENT_TOKEN", "test-agent-token")
	t.Setenv("AGENT_PUBLIC_HOST", "")
	t.Setenv("AGENT_PUBLIC_BASE_URL", "https://random-name.trycloudflare.com")
	t.Setenv("AGENT_WORK_DIR", filepath.Join(t.TempDir(), "agent-work"))

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.PublicBaseURL != "https://random-name.trycloudflare.com" {
		t.Fatalf("PublicBaseURL = %q", cfg.PublicBaseURL)
	}
}

func TestLoadConfigRejectsUnsafePublicBaseURL(t *testing.T) {
	for _, raw := range []string{
		"http://random-name.trycloudflare.com",
		"https://user:pass@example.test",
		"https://example.test:8443",
		"https://example.test/path",
		"https://example.test/?token=secret",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Setenv("CONTROL_PLANE_URL", "https://control.example.test")
			t.Setenv("AGENT_TOKEN", "test-agent-token")
			t.Setenv("AGENT_PUBLIC_HOST", "")
			t.Setenv("AGENT_PUBLIC_BASE_URL", raw)
			t.Setenv("AGENT_WORK_DIR", filepath.Join(t.TempDir(), "agent-work"))
			if _, err := LoadConfig(); err == nil {
				t.Fatalf("LoadConfig() accepted unsafe public base URL %q", raw)
			}
		})
	}
}

func TestPublicURLUsesPublicBaseURL(t *testing.T) {
	got := publicURL("https://random-name.trycloudflare.com", "", 18080)
	want := "https://random-name.trycloudflare.com"
	if got != want {
		t.Fatalf("publicURL() = %q, want %q", got, want)
	}
	if _, err := url.ParseRequestURI(got); err != nil {
		t.Fatalf("publicURL() returned invalid URL: %v", err)
	}
}
