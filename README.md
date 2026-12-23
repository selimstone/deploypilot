# DeployPilot

**A self-hosted deployment control plane built with Go.**

DeployPilot is an early-stage project for managing application projects and tracking deployment lifecycle records from a single control plane. The v0.1 release establishes the backend, PostgreSQL persistence, and a React dashboard foundation.

> **v0.1 scope:** project registry and deployment record management are implemented. Automated builds, GitHub OAuth/webhooks, VPS agents, container rollout, health-based rollback, and production secrets management are not implemented yet.

## Features

- Go HTTP control plane
- PostgreSQL persistence with embedded, versioned SQL migrations
- Project create, list, detail, and delete endpoints
- Deployment record creation and listing
- Validated deployment status transitions
- Health and readiness endpoints
- React + TypeScript dashboard
- Docker Compose development environment
- GitHub Actions CI

## Architecture

```text
React Dashboard
      |
      | HTTP / JSON
      v
Go Control Plane ---- PostgreSQL
      |
      +-- Project API
      +-- Deployment API
      +-- Lifecycle validation
```

## Requirements

- Go 1.25+
- Docker Desktop with Docker Compose
- Node.js 22+ (for the dashboard)

## Quick start

### 1. Start PostgreSQL

```powershell
docker compose up -d postgres
```

The default local database is:
- Database: `deploypilot`
- User: `deploypilot`
- Password: `deploypilot_dev_password`
- Port: `5432`

For anything beyond local development, override the default password using `POSTGRES_PASSWORD`.

### 2. Run the Control Plane

```powershell
go mod download
go run ./cmd/control-plane
```

The server starts at `http://localhost:8080`. Database migrations are applied automatically at startup.

### 3. Run the dashboard

In a second terminal:

```powershell
cd apps/dashboard
npm install
npm run dev
```

Open `http://localhost:5173`.

### Run the full backend stack in Docker

```powershell
docker compose up --build -d
```

The API will be available at `http://localhost:8080`.

## API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/healthz` | Process health |
| GET | `/readyz` | Database readiness |
| GET | `/api/v1/projects` | List projects |
| POST | `/api/v1/projects` | Create project |
| GET | `/api/v1/projects/{id}` | Get project |
| DELETE | `/api/v1/projects/{id}` | Delete project |
| GET | `/api/v1/projects/{id}/deployments` | List project deployments |
| POST | `/api/v1/projects/{id}/deployments` | Create deployment record |
| PATCH | `/api/v1/deployments/{id}/status` | Change deployment status |

### Create a project

```json
{
  "name": "sample-app",
  "repository_url": "https://github.com/owner/sample-app",
  "default_branch": "main"
}
```

### Create a deployment record

```json
{
  "commit_sha": "0123456789abcdef",
  "branch": "main"
}
```

New deployment records start in `pending`. Status changes are validated by the lifecycle state machine.

## Deployment lifecycle

```text
pending -> queued -> building -> built -> deploying -> healthy
    |         |         |        |          |
    +---------+---------+--------+----------+--> failed
                                                |
                                                v
                                          rolling_back
                                                |
                                                v
                                           rolled_back
```

## Development checks

```powershell
gofmt -w cmd internal
go test ./...
go vet ./...
go build ./cmd/control-plane
```

Dashboard:

```powershell
cd apps/dashboard
npm install
npm run build
```

## Security notes

- The default database password is for local development only. Set a strong `POSTGRES_PASSWORD` before exposing services.
- This release does not execute repository code or arbitrary shell commands.
- Do not expose the API publicly without adding authentication, authorization, TLS termination, rate limiting, and production secret management.
- GitHub repository URLs are stored as metadata; no OAuth connection or webhook verification is included in v0.1.

## Roadmap

- [ ] GitHub App authentication and signed webhook processing
- [ ] Isolated build workers and OCI image publishing
- [ ] VPS agent registration and secure task delivery
- [ ] Container deployment and health checks
- [ ] Automated rollback to the last healthy release
- [ ] Environment variables and encrypted secrets
- [ ] Live logs and server monitoring

## License

MIT — see [LICENSE](LICENSE).
