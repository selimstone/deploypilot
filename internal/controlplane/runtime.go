package controlplane

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/selimstone/deploypilot/internal/api"
	"github.com/selimstone/deploypilot/internal/config"
	"github.com/selimstone/deploypilot/internal/database"
	"github.com/selimstone/deploypilot/internal/githubapp"
)

// Runtime owns the shared resources used by the HTTP API process.
type Runtime struct {
	Handler http.Handler
	Port    string
	db      *pgxpool.Pool
}

// New loads configuration, connects to PostgreSQL, applies migrations, and
// constructs the complete Control Plane HTTP handler.
func New() (*Runtime, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	startup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	db, err := database.New(startup, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err := database.Migrate(startup, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("run database migrations: %w", err)
	}

	githubApp, err := githubapp.New(githubapp.Config{
		AppID:              cfg.GitHubAppID,
		PrivateKeyBase64:   cfg.GitHubAppPrivateKeyBase64,
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("configure GitHub App: %w", err)
	}

	h := api.New(db)
	h = api.WithCredentialRoutes(db, cfg.AdminAPIKey, cfg.AgentRegistrationSecret, h)
	h = api.WithAgentRoutes(db, cfg.AgentRegistrationSecret, h)
	h = api.WithAgentTaskRoutes(db, h)
	h = api.WithAgentGitHubCredentialRoutes(db, githubApp, h)
	h = api.WithGitHubAppRoutes(db, githubApp, cfg.GitHubAppSlug, h)
	h = api.WithDeploymentRoutes(db, h)
	h = api.WithDatabaseAdminAuth(db, cfg.AdminAPIKey, h)
	h = api.WithCORS(cfg.AllowedOrigins, h)

	return &Runtime{Handler: h, Port: cfg.Port, db: db}, nil
}

// Close releases the PostgreSQL connection pool.
func (r *Runtime) Close() {
	if r != nil && r.db != nil {
		r.db.Close()
	}
}
