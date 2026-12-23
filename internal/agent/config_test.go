package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigCreatesWorkDir(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "nested", "agent-work")
	t.Setenv("CONTROL_PLANE_URL", "http://127.0.0.1:18080")
	t.Setenv("AGENT_TOKEN", "test-agent-token")
	t.Setenv("AGENT_PUBLIC_HOST", "127.0.0.1")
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
		t.Fatalf("agent work directory was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("agent work path is not a directory: %s", workDir)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("work directory permissions = %04o, want 0700", got)
	}
}
