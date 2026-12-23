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

func TestAgentGitHubCredentialRouteRequiresRunningOwnedTask(t *testing.T) {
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

	const registrationSecret = "github-token-route-test-registration-secret"
	handler := WithAgentGitHubCredentialRoutes(db, nil,
		WithAgentRoutes(db, registrationSecret, http.NotFoundHandler()))
	call := func(method, path, body, bearer, registration string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if registration != "" {
			req.Header.Set("X-Registration-Secret", registration)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}

	registered := call(http.MethodPost, "/api/v1/agents/register", `{"name":"github-token-route-agent"}`, "", registrationSecret)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register agent status=%d body=%s", registered.Code, registered.Body.String())
	}
	var agent struct {
		ID string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(registered.Body.Bytes(), &agent); err != nil {
		t.Fatalf("decode agent response: %v", err)
	}
	if agent.ID == "" || agent.Token == "" {
		t.Fatal("agent registration omitted ID or token")
	}
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM agents WHERE id=$1::uuid", agent.ID)
	}()

	var taskID string
	err = db.QueryRow(ctx, `
		INSERT INTO agent_tasks(agent_id,task_type,payload)
		VALUES($1::uuid,'deployment.deploy','{"github_installation_id":123456}'::jsonb)
		RETURNING id::text
	`, agent.ID).Scan(&taskID)
	if err != nil {
		t.Fatalf("create credential test task: %v", err)
	}

	queued := call(http.MethodPost, "/api/v1/agents/tasks/"+taskID+"/github-token", `{}`, agent.Token, "")
	if queued.Code != http.StatusConflict {
		t.Fatalf("queued task must not receive a GitHub token: status=%d body=%s", queued.Code, queued.Body.String())
	}

	_, err = db.Exec(ctx, `
		UPDATE agent_tasks
		SET status='running',attempt_count=1,lease_expires_at=NOW()+INTERVAL '60 seconds'
		WHERE id=$1::uuid AND agent_id=$2::uuid
	`, taskID, agent.ID)
	if err != nil {
		t.Fatalf("mark credential test task running: %v", err)
	}

	unconfigured := call(http.MethodPost, "/api/v1/agents/tasks/"+taskID+"/github-token", `{}`, agent.Token, "")
	if unconfigured.Code != http.StatusServiceUnavailable || !strings.Contains(unconfigured.Body.String(), "github_app_not_configured") {
		t.Fatalf("unconfigured GitHub App should fail closed: status=%d body=%s", unconfigured.Code, unconfigured.Body.String())
	}

	revoke := call(http.MethodDelete, "/api/v1/agents/"+agent.ID, "", "", registrationSecret)
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke agent status=%d body=%s", revoke.Code, revoke.Body.String())
	}
	revoked := call(http.MethodPost, "/api/v1/agents/tasks/"+taskID+"/github-token", `{}`, agent.Token, "")
	if revoked.Code != http.StatusUnauthorized {
		t.Fatalf("revoked agent token accepted: status=%d body=%s", revoked.Code, revoked.Body.String())
	}
}
