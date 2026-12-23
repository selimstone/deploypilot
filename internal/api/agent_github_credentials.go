package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/selimstone/deploypilot/internal/githubapp"
)

type agentGitHubCredentialRoutes struct {
	db  *pgxpool.Pool
	app *githubapp.Client
}

func WithAgentGitHubCredentialRoutes(db *pgxpool.Pool, app *githubapp.Client, next http.Handler) http.Handler {
	routes := agentGitHubCredentialRoutes{db: db, app: app}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) == 6 && parts[0] == "api" && parts[1] == "v1" &&
			parts[2] == "agents" && parts[3] == "tasks" &&
			validUUID(parts[4]) && parts[5] == "github-token" {
			if r.Method != http.MethodPost {
				writeAgentErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
				return
			}
			routes.githubToken(w, r, parts[4])
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a agentGitHubCredentialRoutes) githubToken(w http.ResponseWriter, r *http.Request, taskID string) {
	rawToken := readBearerToken(r)
	if rawToken == "" {
		writeAgentErr(w, http.StatusUnauthorized, "unauthorized", "Bearer token required")
		return
	}
	hashBytes := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hashBytes[:])

	var agentID string
	err := a.db.QueryRow(r.Context(), `
		UPDATE agents
		SET last_seen_at=NOW()
		WHERE token_hash=$1 AND status='active'
		RETURNING id::text
	`, tokenHash).Scan(&agentID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAgentErr(w, http.StatusUnauthorized, "invalid_agent_token", "Invalid or revoked agent token")
		return
	}
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not authenticate agent")
		return
	}

	var payload []byte
	err = a.db.QueryRow(r.Context(), `
		SELECT payload
		FROM agent_tasks
		WHERE id=$1::uuid AND agent_id=$2::uuid
			AND status='running' AND lease_expires_at>NOW()
	`, taskID, agentID).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		writeAgentErr(w, http.StatusConflict, "task_not_running", "Task is not running for this agent")
		return
	}
	if err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "database_error", "Could not read task credentials")
		return
	}

	var taskPayload struct {
		GitHubInstallationID int64 `json:"github_installation_id"`
	}
	if err := json.Unmarshal(payload, &taskPayload); err != nil {
		writeAgentErr(w, http.StatusInternalServerError, "invalid_task_payload", "Task payload is invalid")
		return
	}
	if taskPayload.GitHubInstallationID <= 0 {
		writeAgentErr(w, http.StatusConflict, "public_repository", "This deployment does not require a GitHub App token")
		return
	}
	if a.app == nil || !a.app.Configured() {
		writeAgentErr(w, http.StatusServiceUnavailable, "github_app_not_configured", "GitHub App credentials are not configured on the Control Plane")
		return
	}

	token, err := a.app.CreateInstallationToken(r.Context(), taskPayload.GitHubInstallationID)
	if err != nil {
		writeAgentErr(w, http.StatusBadGateway, "github_token_error", "Could not create a short-lived GitHub installation token")
		return
	}
	writeAgentJSON(w, http.StatusOK, map[string]any{
		"token":      token.Token,
		"expires_at": token.ExpiresAt,
	})
}
