package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/selimstone/deploypilot/internal/githubapp"
)

type GitHubAppService interface {
	Configured() bool
	ListInstallations(context.Context) ([]githubapp.Installation, error)
	ListRepositories(context.Context, int64) ([]githubapp.Repository, error)
	GetRepository(context.Context, int64, string) (githubapp.Repository, error)
	CreateInstallationToken(context.Context, int64) (githubapp.InstallationToken, error)
}

type githubAppRoutes struct {
	db *pgxpool.Pool
	app GitHubAppService
	slug string
}

func WithGitHubAppRoutes(db *pgxpool.Pool, app GitHubAppService, slug string, next http.Handler) http.Handler {
	routes := githubAppRoutes{db: db, app: app, slug: strings.TrimSpace(slug)}
	if routes.slug == "" {
		routes.slug = "deploypilotv22"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/github/installations" && r.Method == http.MethodGet:
			routes.listInstallations(w, r)
			return
		case strings.HasPrefix(r.URL.Path, "/api/v1/github/installations/"):
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/github/installations/"), "/")
			if len(parts) == 2 && parts[1] == "repositories" && r.Method == http.MethodGet {
				installationID, err := strconv.ParseInt(parts[0], 10, 64)
				if err != nil || installationID <= 0 {
					writeError(w, 400, "validation_error", "Invalid GitHub installation ID")
					return
				}
				routes.listRepositories(w, r, installationID)
				return
			}
		case r.URL.Path == "/api/v1/github/projects" && r.Method == http.MethodPost:
			routes.createProject(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (g githubAppRoutes) configured(w http.ResponseWriter) bool {
	if g.app == nil || !g.app.Configured() {
		writeError(w, http.StatusServiceUnavailable, "github_app_not_configured", "Configure GITHUB_APP_ID and GITHUB_APP_PRIVATE_KEY_BASE64 to connect GitHub")
		return false
	}
	return true
}

func (g githubAppRoutes) listInstallations(w http.ResponseWriter, r *http.Request) {
	if !g.configured(w) {
		return
	}
	installations, err := g.app.ListInstallations(r.Context())
	if err != nil {
		writeError(w, 502, "github_api_error", "Could not list GitHub App installations")
		return
	}
	if installations == nil {
		installations = make([]githubapp.Installation, 0)
	}
	writeJSON(w, 200, map[string]any{
		"installations": installations,
		"count": len(installations),
		"install_url": "https://github.com/apps/" + g.slug + "/installations/new",
	})
}

func (g githubAppRoutes) listRepositories(w http.ResponseWriter, r *http.Request, installationID int64) {
	if !g.configured(w) {
		return
	}
	repositories, err := g.app.ListRepositories(r.Context(), installationID)
	if err != nil {
		writeError(w, 502, "github_api_error", "Could not list repositories for this GitHub App installation")
		return
	}
	if repositories == nil {
		repositories = make([]githubapp.Repository, 0)
	}
	writeJSON(w, 200, map[string]any{
		"repositories": repositories,
		"count": len(repositories),
	})
}

func (g githubAppRoutes) createProject(w http.ResponseWriter, r *http.Request) {
	if !g.configured(w) {
		return
	}
	var input struct {
		InstallationID int64  `json:"installation_id"`
		Repository     string `json:"repository_full_name"`
		DefaultBranch  string `json:"default_branch"`
		ContainerPort  int    `json:"container_port"`
		HostPort       int    `json:"host_port"`
		HealthCheckPath string `json:"health_check_path"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.InstallationID <= 0 {
		writeError(w, 400, "validation_error", "installation_id must be positive")
		return
	}
	repository, err := g.app.GetRepository(r.Context(), input.InstallationID, input.Repository)
	if err != nil {
		writeError(w, 400, "repository_unavailable", "The selected repository is not available to this GitHub App installation")
		return
	}
	branch := strings.TrimSpace(input.DefaultBranch)
	if branch == "" {
		branch = repository.DefaultBranch
	}
	if branch == "" {
		branch = "main"
	}
	if !validGitBranch(branch) {
		writeError(w, 400, "validation_error", "Invalid default branch")
		return
	}
	if input.ContainerPort == 0 {
		input.ContainerPort = 3000
	}
	if input.HealthCheckPath == "" {
		input.HealthCheckPath = "/"
	}
	if !validProjectRuntimeConfig(input.ContainerPort, input.HostPort, input.HealthCheckPath) {
		writeError(w, 400, "validation_error", "Invalid container port, host port or health check path")
		return
	}

	name := repository.Name
	if name == "" {
		name = repository.FullName
	}
	var project Project
	err = g.db.QueryRow(r.Context(), `
		INSERT INTO projects(name, repository_url, default_branch, container_port, host_port, health_check_path, github_installation_id)
		VALUES($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, repository_url, default_branch, container_port, host_port, health_check_path, github_installation_id, created_at, updated_at
	`, name, repository.HTMLURL, branch, input.ContainerPort, input.HostPort, input.HealthCheckPath, input.InstallationID).Scan(
		&project.ID, &project.Name, &project.RepositoryURL, &project.DefaultBranch,
		&project.ContainerPort, &project.HostPort, &project.HealthCheckPath,
		&project.GitHubInstallationID, &project.CreatedAt, &project.UpdatedAt,
	)
	if err != nil {
		writeError(w, 500, "database_error", "Could not create GitHub project")
		return
	}
	writeJSON(w, 201, map[string]any{"data": project})
}

func validGitBranch(branch string) bool {
	if branch == "" || len(branch) > 120 || branch == "@" ||
		strings.HasPrefix(branch, "-") || strings.HasPrefix(branch, "/") ||
		strings.HasSuffix(branch, "/") || strings.HasSuffix(branch, ".") ||
		strings.HasPrefix(branch, ".") || strings.Contains(branch, "..") ||
		strings.Contains(branch, "//") || strings.Contains(branch, "@{") {
		return false
	}
	if strings.ContainsAny(branch, " ~^:?*[\\\\") {
		return false
	}
	for _, r := range branch {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	for _, component := range strings.Split(branch, "/") {
		if component == "" || strings.HasPrefix(component, ".") || strings.HasSuffix(strings.ToLower(component), ".lock") {
			return false
		}
	}
	return true
}
