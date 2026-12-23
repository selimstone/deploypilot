# DeployPilot

**A self-hosted deployment control plane built with Go.**

DeployPilot is an early-stage self-hosted deployment platform designed to manage application projects and automate deployments through a centralized control plane.

The project combines a Go backend, PostgreSQL persistence, and a React + TypeScript dashboard.

> **Current development status:** The initial frontend implementation is complete. Backend infrastructure for automated deployments, VPS agent communication, and build orchestration is actively under development.

## Project Status

| Component | Status |
|---|---|
| React Dashboard | Complete |
| Projects Management | Implemented |
| Deployments Management | Implemented |
| Servers Dashboard | Initial UI complete |
| Settings Dashboard | Initial UI complete |
| Go Control Plane | Implemented |
| PostgreSQL Persistence | Implemented |
| VPS Agent | Planned |
| Automated Build System | In Progress |
| Docker Deployment Engine | Planned |
| Automatic Rollback | Planned |

## Features

### Frontend
- Dark, responsive dashboard
- Project creation, listing, and management
- Deployment history and status tracking
- Server management interface
- Settings interface
- API integration with the Go control plane

### Backend
- Go HTTP control plane
- PostgreSQL persistence with embedded, versioned SQL migrations
- Project create, list, detail, and delete endpoints
- Deployment record creation and listing
- Validated deployment status transitions
- Health and readiness endpoints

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
      |
      +-- [Planned] Agent Communication
      +-- [Planned] Build Orchestration
      +-- [Planned] Deployment Engine
```

## Requirements

- Go 1.25+
- Docker Desktop with Docker Compose
- Node.js 22+ (for the dashboard)

## Quick Start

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

The server starts at `http://localhost:8080`.

Database migrations are applied automatically at startup.

### 3. Run the Dashboard

In a second terminal:

```powershell
cd apps/dashboard
npm install
npm run dev
```

Open `http://localhost:5173`.

### Run the Full Backend Stack in Docker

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

### Create a Project

```json
{
  "name": "sample-app",
  "repository_url": "https://github.com/owner/sample-app",
  "default_branch": "main"
}
```

### Create a Deployment Record

```json
{
  "commit_sha": "0123456789abcdef",
  "branch": "main"
}
```

New deployment records start in `pending`. Status changes are validated by the lifecycle state machine.

**Note:** Creating a deployment record does not yet trigger an actual build or container deployment.

## Deployment Lifecycle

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

The lifecycle state machine validates status transitions. Automated execution and health-based rollback are planned backend capabilities.

## Development Checks

Backend:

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

## Security Notes

- The default database password is for local development only.
- This release does not execute repository code or arbitrary shell commands.
- Do not expose the API publicly without authentication, authorization, TLS termination, rate limiting, and production secret management.
- GitHub repository URLs are stored as metadata; OAuth and webhook verification are not yet implemented.

## Roadmap

- [ ] GitHub App authentication and signed webhook processing
- [ ] VPS agent registration and authentication
- [ ] Secure agent-to-control-plane communication
- [ ] Isolated build workers
- [ ] OCI image building and publishing
- [ ] Docker-based container deployment
- [ ] Deployment health checks
- [ ] Automated rollback to the last healthy release
- [ ] Environment variables and encrypted secrets
- [ ] Live logs and server monitoring

## License

MIT — see [LICENSE](LICENSE).