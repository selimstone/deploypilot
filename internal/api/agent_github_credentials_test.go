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
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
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
	base := WithAgentTaskRoutes(db, registrationSecret,
		WithAgentRoutes(db, registrationSecret, http.NotFoundHandler()))
	handler := WithAgentGitHubCredentialRoutes(db, nil, base)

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
		ID    string `json:"id"`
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

	created := call(http.MethodPost, "/api/v1/agents/"+agent.ID+"/tasks",
		`{"task_type":"deployment.deploy","payload":{"github_installation_id":123456}}`,
		"", registrationSecret)
	if created.Code != http.StatusCreated {
		t.Fatalf("create deploy task status=%d body=%s", created.Code, created.Body.String())
	}

	claim := call(http.MethodPost, "/api/v1/agents/tasks/claim", `{}`, agent.Token, "")
	if claim.Code != http.StatusOK {
		t.Fatalf("claim task status=%d body=%s", claim.Code, claim.Body.String())
	}
	var task struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(claim.Body.Bytes(), &task); err != nil {
		t.Fatalf("decode task response: %v", err)
	}
	if task.ID == "" {
		t.Fatal("claim response omitted task ID")
	}

	notRunning := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/github-token", `{}`, agent.Token, "")
	if notRunning.Code != http.StatusConflict {
		t.Fatalf("unstarted task credential status=%d body=%s", notRunning.Code, notRunning.Body.String())
	}

	start := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/start", `{}`, agent.Token, "")
	if start.Code != http.StatusOK {
		t.Fatalf("start task status=%d body=%s", start.Code, start.Body.String())
	}

	disabled := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/github-token", `{}`, agent.Token, "")
	if disabled.Code != http.StatusServiceUnavailable || !strings.Contains(disabled.Body.String(), "github_app_not_configured") {
		t.Fatalf("unconfigured GitHub App should fail closed: status=%d body=%s", disabled.Code, disabled.Body.String())
	}

	revoke := call(http.MethodDelete, "/api/v1/agents/"+agent.ID, "", "", registrationSecret)
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke agent status=%d body=%s", revoke.Code, revoke.Body.String())
	}
	revoked := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/github-token", `{}`, agent.Token, "")
	if revoked.Code != http.StatusUnauthorized {
		t.Fatalf("revoked agent token accepted: status=%d body=%s", revoked.Code, revoked.Body.String())
	}
}
