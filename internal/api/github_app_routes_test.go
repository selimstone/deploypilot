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
	"github.com/selimstone/deploypilot/internal/githubapp"
)

type fakeGitHubAppService struct {
	configured bool
	installations []githubapp.Installation
	repositories map[int64][]githubapp.Repository
	token githubapp.InstallationToken
	lastInstallationID int64
	lastRepository string
}

func (f *fakeGitHubAppService) Configured() bool { return f.configured }
func (f *fakeGitHubAppService) ListInstallations(context.Context) ([]githubapp.Installation, error) {
	return f.installations, nil
}
func (f *fakeGitHubAppService) ListRepositories(_ context.Context, installationID int64) ([]githubapp.Repository, error) {
	f.lastInstallationID = installationID
	return f.repositories[installationID], nil
}
func (f *fakeGitHubAppService) GetRepository(_ context.Context, installationID int64, fullName string) (githubapp.Repository, error) {
	f.lastInstallationID = installationID
	f.lastRepository = fullName
	for _, repository := range f.repositories[installationID] {
		if strings.EqualFold(repository.FullName, fullName) {
			return repository, nil
		}
	}
	return githubapp.Repository{}, os.ErrNotExist
}
func (f *fakeGitHubAppService) CreateInstallationToken(_ context.Context, installationID int64) (githubapp.InstallationToken, error) {
	f.lastInstallationID = installationID
	return f.token, nil
}

func TestGitHubAppInstallationAndRepositoryImportRoutes(t *testing.T) {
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

	const installationID = int64(987123)
	fake := &fakeGitHubAppService{
		configured: true,
		installations: []githubapp.Installation{{
			ID: installationID, TargetType: "User", RepositorySelection: "selected",
			Account: struct {
				Login string `json:"login"`
				Type string `json:"type"`
			}{Login: "selimstone", Type: "User"},
		}},
		repositories: map[int64][]githubapp.Repository{
			installationID: {{
				ID: 1, Name: "private-app", FullName: "selimstone/private-app",
				Private: true, HTMLURL: "https://github.com/selimstone/private-app", DefaultBranch: "trunk",
			}},
		},
	}
	const adminKey = "github-app-route-test-admin-key-with-at-least-32-bytes"
	handler := WithAdminAuth(adminKey, WithGitHubAppRoutes(db, fake, "deploypilotv22", http.NotFoundHandler()))
	call := func(method, path, body, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	unauthorized := call(http.MethodGet, "/api/v1/github/installations", "", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated installation list status=%d", unauthorized.Code)
	}

	installations := call(http.MethodGet, "/api/v1/github/installations", "", adminKey)
	if installations.Code != http.StatusOK {
		t.Fatalf("list installations status=%d body=%s", installations.Code, installations.Body.String())
	}
	if !strings.Contains(installations.Body.String(), "selimstone") || !strings.Contains(installations.Body.String(), "/apps/deploypilotv22/installations/new") {
		t.Fatalf("installation response missing account or install URL: %s", installations.Body.String())
	}

	repositories := call(http.MethodGet, "/api/v1/github/installations/987123/repositories", "", adminKey)
	if repositories.Code != http.StatusOK || !strings.Contains(repositories.Body.String(), "selimstone/private-app") {
		t.Fatalf("list repositories status=%d body=%s", repositories.Code, repositories.Body.String())
	}
	if fake.lastInstallationID != installationID {
		t.Fatalf("repository listing used installation %d, want %d", fake.lastInstallationID, installationID)
	}

	created := call(http.MethodPost, "/api/v1/github/projects", `{
		"installation_id":987123,
		"repository_full_name":"selimstone/private-app",
		"default_branch":"trunk",
		"container_port":8080,
		"host_port":0,
		"health_check_path":"/health"
	}`, adminKey)
	if created.Code != http.StatusCreated {
		t.Fatalf("import repository status=%d body=%s", created.Code, created.Body.String())
	}
	var response struct { Data Project `json:"data"` }
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode imported project: %v", err)
	}
	project := response.Data
	if project.ID == "" || project.GitHubInstallationID != installationID ||
		project.RepositoryURL != "https://github.com/selimstone/private-app" ||
		project.ContainerPort != 8080 || project.HealthCheckPath != "/health" {
		t.Fatalf("unexpected imported project: %+v", project)
	}
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM projects WHERE id=$1", project.ID)
	}()
}

func TestAgentGitHubTokenRouteReturnsShortLivedInstallationToken(t *testing.T) {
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

	const registrationSecret = "github-app-token-test-registration-secret"
	const installationID = int64(123789)
	fake := &fakeGitHubAppService{
		configured: true,
		repositories: map[int64][]githubapp.Repository{
			installationID: {{
				ID: 7, Name: "deploypilot-test", FullName: "selimstone/deploypilot-test",
				Private: true, HTMLURL: "https://github.com/selimstone/deploypilot-test", DefaultBranch: "main",
			}},
		},
		token: githubapp.InstallationToken{
			Token: "ghs-unit-test-installation-token",
			ExpiresAt: time.Now().UTC().Add(45 * time.Minute),
		},
	}

	base := New(db)
	base = WithAgentRoutes(db, registrationSecret, base)
	base = WithAgentTaskRoutes(db, registrationSecret, base)
	handler := WithAgentGitHubCredentialRoutes(db, fake, base)
	handler = WithGitHubAppRoutes(db, fake, "deploypilotv22", handler)
	handler = WithDeploymentRoutes(db, handler)

	call := func(method, path, body, bearer, registration string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if registration != "" {
			req.Header.Set("X-Registration-Secret", registration)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	registered := call(http.MethodPost, "/api/v1/agents/register", `{"name":"github-app-token-agent"}`, "", registrationSecret)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register agent status=%d body=%s", registered.Code, registered.Body.String())
	}
	var agent struct {
		ID string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(registered.Body.Bytes(), &agent); err != nil {
		t.Fatal(err)
	}
	if agent.ID == "" || agent.Token == "" {
		t.Fatal("agent registration omitted ID or token")
	}
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM agents WHERE id=$1::uuid", agent.ID)
	}()

	identity := call(http.MethodGet, "/api/v1/agents/me", "", agent.Token, "")
	if identity.Code != http.StatusOK {
		t.Fatalf("agent heartbeat status=%d body=%s", identity.Code, identity.Body.String())
	}

	imported := call(http.MethodPost, "/api/v1/github/projects", `{
		"installation_id":123789,
		"repository_full_name":"selimstone/deploypilot-test",
		"default_branch":"main",
		"container_port":3000,
		"host_port":0,
		"health_check_path":"/health"
	}`, "", "")
	if imported.Code != http.StatusCreated {
		t.Fatalf("import GitHub project status=%d body=%s", imported.Code, imported.Body.String())
	}
	var projectResponse struct {
		Data Project `json:"data"`
	}
	if err := json.Unmarshal(imported.Body.Bytes(), &projectResponse); err != nil {
		t.Fatal(err)
	}
	project := projectResponse.Data
	if project.ID == "" || project.GitHubInstallationID != installationID {
		t.Fatalf("imported project has no GitHub installation association: %+v", project)
	}
	defer func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM projects WHERE id=$1", project.ID)
	}()

	deployment := call(http.MethodPost, "/api/v1/projects/"+project.ID+"/deployments", `{"commit_sha":"0123456789abcdef","branch":"main"}`, "", "")
	if deployment.Code != http.StatusCreated {
		t.Fatalf("queue deployment status=%d body=%s", deployment.Code, deployment.Body.String())
	}
	var deploymentResponse struct {
		Data deployItem `json:"data"`
	}
	if err := json.Unmarshal(deployment.Body.Bytes(), &deploymentResponse); err != nil {
		t.Fatal(err)
	}
	if deploymentResponse.Data.ID == "" {
		t.Fatal("deployment response omitted ID")
	}

	claim := call(http.MethodPost, "/api/v1/agents/tasks/claim", `{}`, agent.Token, "")
	if claim.Code != http.StatusOK {
		t.Fatalf("claim task status=%d body=%s", claim.Code, claim.Body.String())
	}
	var task struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(claim.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if task.ID == "" {
		t.Fatal("claim response omitted task ID")
	}

	started := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/start", `{}`, agent.Token, "")
	if started.Code != http.StatusOK {
		t.Fatalf("start task status=%d body=%s", started.Code, started.Body.String())
	}

	response := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/github-token", `{}`, agent.Token, "")
	if response.Code != http.StatusOK {
		t.Fatalf("request installation token status=%d body=%s", response.Code, response.Body.String())
	}
	var credential githubapp.InstallationToken
	if err := json.Unmarshal(response.Body.Bytes(), &credential); err != nil {
		t.Fatal(err)
	}
	if credential.Token != fake.token.Token || !credential.ExpiresAt.Equal(fake.token.ExpiresAt) {
		t.Fatalf("unexpected installation credential response: %+v", credential)
	}
	if fake.lastInstallationID != installationID {
		t.Fatalf("token minted for installation %d, want %d", fake.lastInstallationID, installationID)
	}
	if !strings.Contains(response.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("installation token response must not be cached")
	}

	revoked := call(http.MethodDelete, "/api/v1/agents/"+agent.ID, "", "", registrationSecret)
	if revoked.Code != http.StatusOK {
		t.Fatalf("revoke agent status=%d body=%s", revoked.Code, revoked.Body.String())
	}
	denied := call(http.MethodPost, "/api/v1/agents/tasks/"+task.ID+"/github-token", `{}`, agent.Token, "")
	if denied.Code != http.StatusUnauthorized {
		t.Fatalf("revoked Agent token was allowed to mint a GitHub token: %d %s", denied.Code, denied.Body.String())
	}
}
