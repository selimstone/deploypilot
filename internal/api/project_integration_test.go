package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/selimstone/deploypilot/internal/database"
)

func TestProjectRuntimeSettingsLifecycle(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	db, err := database.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	handler := New(db)
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		var input *bytes.Reader
		if body == nil {
			input = bytes.NewReader(nil)
		} else {
			encoded, encodeErr := json.Marshal(body)
			if encodeErr != nil {
				t.Fatalf("encode request: %v", encodeErr)
			}
			input = bytes.NewReader(encoded)
		}
		req := httptest.NewRequest(method, path, input)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	created := call(http.MethodPost, "/api/v1/projects", map[string]any{
		"name": "runtime-settings-integration-test",
		"repository_url": "https://github.com/selimstone/deploypilot-test",
		"default_branch": "main",
		"container_port": 8080,
		"host_port": 0,
		"health_check_path": "/health",
	})
	if created.Code != http.StatusCreated {
		t.Fatalf("create project status=%d body=%s", created.Code, created.Body.String())
	}

	var response struct {
		Data Project `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode created project: %v", err)
	}
	project := response.Data
	if project.ID == "" {
		t.Fatal("create project response omitted ID")
	}
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM projects WHERE id=$1", project.ID)
	}()

	if project.ContainerPort != 8080 || project.HostPort != 0 || project.HealthCheckPath != "/health" {
		t.Fatalf("unexpected project runtime settings: %+v", project)
	}

	updated := call(http.MethodPatch, "/api/v1/projects/"+project.ID, map[string]any{
		"container_port": 4000,
		"health_check_path": "/ready",
	})
	if updated.Code != http.StatusOK {
		t.Fatalf("patch project status=%d body=%s", updated.Code, updated.Body.String())
	}
	if err := json.Unmarshal(updated.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode updated project: %v", err)
	}
	if response.Data.ContainerPort != 4000 || response.Data.HostPort != 0 || response.Data.HealthCheckPath != "/ready" {
		t.Fatalf("patch did not preserve unspecified settings: %+v", response.Data)
	}

	invalid := call(http.MethodPatch, "/api/v1/projects/"+project.ID, map[string]any{
		"container_port": 0,
	})
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid runtime config to return 400, got %d: %s", invalid.Code, invalid.Body.String())
	}
}
