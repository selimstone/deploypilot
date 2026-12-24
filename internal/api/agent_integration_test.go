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

func TestAgentRegistrationTaskLifecycle(t *testing.T) {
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

	const registrationSecret = "test-registration-secret-that-is-long-enough"
	const adminKey = "test-admin-key-that-is-long-enough-for-ci"
	handler := WithDatabaseAdminAuth(db, adminKey, WithAgentTaskRoutes(db, WithAgentRoutes(db, registrationSecret, http.NotFoundHandler())))
	call := func(method, path, body, bearer, registration string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if registration != "" {
			req.Header.Set("X-Registration-Secret", registration)
		}
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}

	unauthorizedEnrollment := call(http.MethodPost, "/api/v1/agents/register", `{"name":"must-not-register"}`, "", registrationSecret)
	if unauthorizedEnrollment.Code != http.StatusUnauthorized {
		t.Fatalf("registration without Admin Key was allowed: %d", unauthorizedEnrollment.Code)
	}
	missingRegistrationSecret := call(http.MethodPost, "/api/v1/agents/register", `{"name":"must-not-register"}`, adminKey, "")
	if missingRegistrationSecret.Code != http.StatusUnauthorized {
		t.Fatalf("registration without Registration Secret was allowed: %d", missingRegistrationSecret.Code)
	}

	register := call(http.MethodPost, "/api/v1/agents/register", `{"name":"ci-lifecycle-agent"}`, adminKey, registrationSecret)
	if register.Code != http.StatusCreated {
		t.Fatalf("registration with both credentials status=%d body=%s", register.Code, register.Body.String())
	}
	var agent struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(register.Body.Bytes(), &agent); err != nil {
		t.Fatal(err)
	}
	if agent.ID == "" || agent.Token == "" {
		t.Fatal("registration response omitted ID or one-time token")
	}
	defer func() { _, _ = db.Exec(context.Background(), "DELETE FROM agents WHERE id=$1::uuid", agent.ID) }()

	identity := call(http.MethodGet, "/api/v1/agents/me", "", agent.Token, "")
	if identity.Code != http.StatusOK {
		t.Fatalf("agent identity status=%d body=%s", identity.Code, identity.Body.String())
	}

	rename := call(http.MethodPatch, "/api/v1/agents/"+agent.ID, `{"name":"renamed-ci-agent"}`, adminKey, "")
	if rename.Code != http.StatusOK || !strings.Contains(rename.Body.String(), `"name":"renamed-ci-agent"`) {
		t.Fatalf("agent rename status=%d body=%s", rename.Code, rename.Body.String())
	}
	identity = call(http.MethodGet, "/api/v1/agents/me", "", agent.Token, "")
	if identity.Code != http.StatusOK || !strings.Contains(identity.Body.String(), `"name":"renamed-ci-agent"`) {
		t.Fatalf("renamed agent identity status=%d body=%s", identity.Code, identity.Body.String())
	}

	create := call(http.MethodPost, "/api/v1/agents/"+agent.ID+"/tasks", `{"task_type":"agent.ping","payload":{}}`, adminKey, "")
	if create.Code != http.StatusCreated {
		t.Fatalf("task create status=%d body=%s", create.Code, create.Body.String())
	}

	claim := call(http.MethodPost, "/api/v1/agents/tasks/claim", `{}`, agent.Token, "")
	if claim.Code != http.StatusOK {
		t.Fatalf("task claim status=%d body=%s", claim.Code, claim.Body.String())
	}
	var task struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(claim.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if task.ID == "" || task.Status != "leased" {
		t.Fatalf("unexpected claimed task: %+v", task)
	}

	start := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/start", `{}`, agent.Token, "")
	if start.Code != http.StatusOK {
		t.Fatalf("task start status=%d body=%s", start.Code, start.Body.String())
	}
	result := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/result", `{"status":"succeeded","result":{"message":"pong"}}`, agent.Token, "")
	if result.Code != http.StatusOK {
		t.Fatalf("task result status=%d body=%s", result.Code, result.Body.String())
	}

	list := call(http.MethodGet, "/api/v1/agents/"+agent.ID+"/tasks", "", adminKey, "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "succeeded") {
		t.Fatalf("task list status=%d body=%s", list.Code, list.Body.String())
	}

	revoke := call(http.MethodDelete, "/api/v1/agents/"+agent.ID, "", adminKey, "")
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke status=%d body=%s", revoke.Code, revoke.Body.String())
	}
	identity = call(http.MethodGet, "/api/v1/agents/me", "", agent.Token, "")
	if identity.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token remained valid: status=%d", identity.Code)
	}
}
