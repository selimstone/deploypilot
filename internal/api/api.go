package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/selimstone/deploypilot/internal/deployments"
)

type API struct {
	db *pgxpool.Pool
}

type Project struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	RepositoryURL string    `json:"repository_url"`
	DefaultBranch string    `json:"default_branch"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Deployment struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	CommitSHA string    `json:"commit_sha"`
	Branch    string    `json:"branch"`
	ImageRef  *string   `json:"image_ref,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func New(db *pgxpool.Pool) http.Handler {
	a := &API{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.ready)
	mux.HandleFunc("GET /api/v1/projects", a.listProjects)
	mux.HandleFunc("POST /api/v1/projects", a.createProject)
	mux.HandleFunc("GET /api/v1/projects/{id}", a.getProject)
	mux.HandleFunc("DELETE /api/v1/projects/{id}", a.deleteProject)
	mux.HandleFunc("GET /api/v1/projects/{id}/deployments", a.listDeployments)
	mux.HandleFunc("POST /api/v1/projects/{id}/deployments", a.createDeployment)
	mux.HandleFunc("PATCH /api/v1/deployments/{id}/status", a.updateDeploymentStatus)
	return cors(mux)
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "deploypilot-control-plane"})
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.db.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", "Database is not ready")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "database": "connected"})
}

func (a *API) listProjects(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT id, name, repository_url, default_branch, created_at, updated_at FROM projects ORDER BY created_at DESC`)
	if err != nil {
		writeError(w, 500, "database_error", "Could not list projects")
		return
	}
	defer rows.Close()
	items := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.RepositoryURL, &p.DefaultBranch, &p.CreatedAt, &p.UpdatedAt); err != nil {
			writeError(w, 500, "database_error", "Could not read projects")
			return
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		writeError(w, 500, "database_error", "Could not read projects")
		return
	}
	writeJSON(w, 200, map[string]any{"data": items})
}

func (a *API) createProject(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name          string `json:"name"`
		RepositoryURL string `json:"repository_url"`
		DefaultBranch string `json:"default_branch"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.RepositoryURL = strings.TrimSpace(input.RepositoryURL)
	input.DefaultBranch = strings.TrimSpace(input.DefaultBranch)
	if input.Name == "" || len(input.Name) > 120 {
		writeError(w, 400, "validation_error", "Name is required and must be at most 120 characters")
		return
	}
	if !validRepositoryURL(input.RepositoryURL) {
		writeError(w, 400, "validation_error", "repository_url must be a valid HTTPS URL")
		return
	}
	if input.DefaultBranch == "" {
		input.DefaultBranch = "main"
	}
	if len(input.DefaultBranch) > 120 {
		writeError(w, 400, "validation_error", "default_branch must be at most 120 characters")
		return
	}
	var p Project
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO projects(name, repository_url, default_branch)
		VALUES($1, $2, $3)
		RETURNING id, name, repository_url, default_branch, created_at, updated_at
	`, input.Name, input.RepositoryURL, input.DefaultBranch).Scan(&p.ID, &p.Name, &p.RepositoryURL, &p.DefaultBranch, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		writeError(w, 500, "database_error", "Could not create project")
		return
	}
	writeJSON(w, 201, map[string]any{"data": p})
}

func (a *API) getProject(w http.ResponseWriter, r *http.Request) {
	var p Project
	err := a.db.QueryRow(r.Context(), `SELECT id, name, repository_url, default_branch, created_at, updated_at FROM projects WHERE id=$1`, r.PathValue("id")).
		Scan(&p.ID, &p.Name, &p.RepositoryURL, &p.DefaultBranch, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "not_found", "Project not found")
		return
	}
	if err != nil {
		writeError(w, 500, "database_error", "Could not get project")
		return
	}
	writeJSON(w, 200, map[string]any{"data": p})
}

func (a *API) deleteProject(w http.ResponseWriter, r *http.Request) {
	tag, err := a.db.Exec(r.Context(), `DELETE FROM projects WHERE id=$1`, r.PathValue("id"))
	if err != nil {
		writeError(w, 500, "database_error", "Could not delete project")
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, 404, "not_found", "Project not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listDeployments(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	rows, err := a.db.Query(r.Context(), `SELECT id, project_id, commit_sha, branch, image_ref, status, created_at, updated_at FROM deployments WHERE project_id=$1 ORDER BY created_at DESC`, projectID)
	if err != nil {
		writeError(w, 500, "database_error", "Could not list deployments")
		return
	}
	defer rows.Close()
	items := make([]Deployment, 0)
	for rows.Next() {
		var d Deployment
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.CommitSHA, &d.Branch, &d.ImageRef, &d.Status, &d.CreatedAt, &d.UpdatedAt); err != nil {
			writeError(w, 500, "database_error", "Could not read deployments")
			return
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		writeError(w, 500, "database_error", "Could not read deployments")
		return
	}
	writeJSON(w, 200, map[string]any{"data": items})
}

func (a *API) createDeployment(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	var input struct {
		CommitSHA string `json:"commit_sha"`
		Branch    string `json:"branch"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.CommitSHA = strings.TrimSpace(input.CommitSHA)
	input.Branch = strings.TrimSpace(input.Branch)
	if input.CommitSHA == "" || len(input.CommitSHA) > 64 {
		writeError(w, 400, "validation_error", "commit_sha is required and must be at most 64 characters")
		return
	}
	if input.Branch == "" || len(input.Branch) > 120 {
		writeError(w, 400, "validation_error", "branch is required and must be at most 120 characters")
		return
	}
	var d Deployment
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO deployments(project_id, commit_sha, branch)
		SELECT id, $2, $3 FROM projects WHERE id=$1
		RETURNING id, project_id, commit_sha, branch, image_ref, status, created_at, updated_at
	`, projectID, input.CommitSHA, input.Branch).Scan(&d.ID, &d.ProjectID, &d.CommitSHA, &d.Branch, &d.ImageRef, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "not_found", "Project not found")
		return
	}
	if err != nil {
		writeError(w, 500, "database_error", "Could not create deployment")
		return
	}
	writeJSON(w, 201, map[string]any{"data": d})
}

func (a *API) updateDeploymentStatus(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Status string `json:"status"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	target := deployments.Status(input.Status)
	var current string
	err := a.db.QueryRow(r.Context(), `SELECT status FROM deployments WHERE id=$1`, r.PathValue("id")).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "not_found", "Deployment not found")
		return
	}
	if err != nil {
		writeError(w, 500, "database_error", "Could not get deployment")
		return
	}
	if err := deployments.ValidateTransition(deployments.Status(current), target); err != nil {
		writeError(w, 409, "invalid_transition", err.Error())
		return
	}
	var d Deployment
	err = a.db.QueryRow(r.Context(), `
		UPDATE deployments SET status=$2, updated_at=NOW()
		WHERE id=$1
		RETURNING id, project_id, commit_sha, branch, image_ref, status, created_at, updated_at
	`, r.PathValue("id"), string(target)).Scan(&d.ID, &d.ProjectID, &d.CommitSHA, &d.Branch, &d.ImageRef, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		writeError(w, 500, "database_error", "Could not update deployment")
		return
	}
	writeJSON(w, 200, map[string]any{"data": d})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, 400, "invalid_json", "Request body must be valid JSON with supported fields")
		return false
	}
	return true
}

func validRepositoryURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, "github.com") && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
