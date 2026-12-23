# DeployPilot

**A self-hosted deployment control plane with a Go agent and Docker-based deployment runner.**

DeployPilot v0.2 is a self-hosted deployment control plane with a Go Agent, Docker-based builds, project-specific runtime settings, health checks, deployment logs and rollback. The optional GitHub App integration imports repositories and grants short-lived access tokens for private-repository checkouts.

## What v0.2 includes

- Go Control Plane and PostgreSQL with versioned embedded migrations.
- Admin API protected by a bearer key.
- Linux agents (including WSL2 + Docker Desktop hosts) registered using a one-time token. Only the SHA-256 hash is stored; tokens can be revoked.
- Outbound agent polling with database-backed 60-second leases and retry limits.
- Public HTTPS GitHub repository checkout at an exact commit SHA.
- Optional GitHub App integration: list installations and repositories, import private repositories, and mint short-lived installation tokens only for active deployment tasks.
- Docker image build from a repository-root `Dockerfile`.
- Container deployment with HTTP health checks.
- Deployment status, basic operational logs, public URL and previous-container rollback.
- Dashboard settings for session-only API credentials, agent registration/revocation, deployment logs, project port/health configuration and GitHub App repository import.

## Important security and scope notes

DeployPilot is a **single-workspace self-hosted tool**, not a multi-tenant hosted PaaS. An Agent needs Docker daemon access; this is effectively root access on that host. Register agents only on servers you control and deploy only source repositories you trust. Docker builds execute repository-controlled build instructions.

v0.2 supports **public HTTPS GitHub repositories** by default and **private repositories through the optional GitHub App integration**. Private-repository access requires the App ID/private key to be configured on the Control Plane and the App to be installed on the selected repository with Contents read-only permission. The private checkout path is implemented; the current end-to-end evidence exercises the App installation flow against a public test repository, so a private-only clone has not yet been independently verified. Deployments require a root-level Dockerfile. Registry push, build sandboxing, application environment-secret injection, multi-tenant isolation, domain routing and built-in TLS termination are not included. The agent creates HTTP URLs on the published host port. Put a TLS reverse proxy and firewall rules in front of applications before exposing them publicly.

The deployment strategy stops the existing project container before starting the replacement, then probes the new container. If the new container fails its health check, the agent restarts the previous container. This is a short-downtime replacement, not a zero-downtime rolling deployment.

## Architecture

```text
React + TypeScript Dashboard
       | HTTPS / admin bearer key
       v
Go Control Plane -------- PostgreSQL
       | GitHub App JWT / short-lived installation token
       v
GitHub App API
       ^                     |
       | outbound HTTPS      | projects, agents, leased tasks,
       |                     | deployments and deployment logs
Go Agent <------------------+
       |
       +-- Git checkout at exact commit
       +-- Docker image build
       +-- Docker container replacement
       +-- HTTP health check
       +-- task result reporting
```

Agents initiate connections to the Control Plane. No inbound agent listener is opened.

## Requirements

### Control Plane
- Go 1.26+ (for local development/builds)
- PostgreSQL 15+ (PostgreSQL 17 is used by Compose)
- Docker Engine and Docker Compose (bundled stack)
- Node.js 22+ and npm (dashboard)
- HTTPS reverse proxy for remote/production access

### Agent host
- Linux VPS recommended
- Docker Engine and Git
- Network access to the Control Plane and public GitHub
- Public hostname or IP address for generated application URLs

## Quick start: Control Plane

1. Copy `.env.example` to `.env`.
2. Generate three independent random values:

   ```bash
   openssl rand -hex 32
   openssl rand -hex 32
   openssl rand -hex 32
   ```

3. Set `POSTGRES_PASSWORD`, `ADMIN_API_KEY`, and `AGENT_REGISTRATION_SECRET` in `.env`. Use separate values. Set `DASHBOARD_ORIGINS` to the exact browser origin(s), comma-separated. Never expose the admin key in a `VITE_*` variable.
4. Start the database and Control Plane:

   ```bash
   docker compose up --build -d
   ```

   The API listens on `127.0.0.1:8080` by default. Migrations run automatically at startup. Put a reverse proxy with HTTPS in front of the API for remote dashboard and agent access.

5. Optional: configure the GitHub App for private repository support. Set `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_BASE64` and `GITHUB_APP_SLUG=deploypilotv22` in the Control Plane environment. The App ID and private key must be configured together. To create the base64 value on Windows PowerShell:
 
   ```powershell
   [Convert]::ToBase64String([IO.File]::ReadAllBytes("C:\path\to\deploypilotv22.pem"))
   ```

   Configure the App with Repository contents **Read-only**, install it on the repositories you want to import, then use **Projects → Import from GitHub** in the dashboard. The private key must remain in a server-side environment variable or secret store; do not commit it or expose it through a `VITE_*` variable. The App integration does not currently implement GitHub user login/OAuth.

6. Build/run the dashboard:

   ```bash
   cd apps/dashboard
   npm ci
   # Copy .env.example to .env.local, then set VITE_API_URL to the Control Plane URL.
   npm run build
   npm run dev
   ```

7. Open the dashboard and go to **Settings**. Enter `ADMIN_API_KEY` and `AGENT_REGISTRATION_SECRET`. The dashboard stores these values in the current browser session only. The admin key is sent as a Bearer token; the registration secret is used for agent administration.

## Register a Linux agent

1. In the dashboard, open **Servers** and select **Register agent**. The token is displayed once. Copy it immediately.
2. Build the agent binary:

   ```bash
   go build -trimpath -ldflags="-s -w" -o deploypilot-agent ./cmd/agent
   ```

3. Copy the binary to a Linux host with Git and Docker Engine access. For WSL2, enable Ubuntu integration in Docker Desktop instead of installing a second Docker daemon. Create a dedicated service user and grant Docker access. Remember that Docker access is effectively root access.
4. Create a root-readable environment file, for example `/etc/deploypilot/agent.env`:

   ```ini
   CONTROL_PLANE_URL=https://control.example.com
   AGENT_TOKEN=PASTE_THE_ONE_TIME_TOKEN
   AGENT_PUBLIC_HOST=deploy.example.com
   AGENT_NAME=production-vps-1
   AGENT_POLL_INTERVAL=5s
   ```

   `AGENT_PUBLIC_HOST` is a hostname or IP only, without scheme, path or port. Alternatively, `AGENT_PUBLIC_BASE_URL` must be an HTTPS origin without a port or path; it is useful with a Cloudflare Quick Tunnel for one test app. When using a single Quick Tunnel, set that project's host port to a fixed free port (for example `18080`) and point the tunnel to `http://localhost:18080`. The Quick Tunnel URL is temporary and changes when the tunnel restarts. On a normal host, the Agent builds application URLs from the public host and published port. Put a TLS reverse proxy in front of public applications.

5. Install the binary and systemd unit:

   ```bash
   sudo useradd --system --home /var/lib/deploypilot --create-home deploypilot
   sudo usermod -aG docker deploypilot
   sudo install -m 0755 deploypilot-agent /usr/local/bin/deploypilot-agent
   sudo chown root:root /etc/deploypilot/agent.env
   sudo chmod 600 /etc/deploypilot/agent.env
   sudo install -m 0644 deploy/systemd/deploypilot-agent.service /etc/systemd/system/deploypilot-agent.service
   sudo systemctl daemon-reload
   sudo systemctl enable --now deploypilot-agent
   sudo systemctl status deploypilot-agent
   ```

   Add `AGENT_WORK_DIR=/var/lib/deploypilot` to the environment file. The supplied systemd unit uses a dedicated account, a restricted filesystem view and the Docker supplementary group. Docker access is still effectively root access. Keep the token out of shell history and logs.

The agent authenticates and polls for tasks every five seconds by default. It renews its task lease during longer-running builds and deployments.

## Run an Agent on Windows 11 with WSL2 + Docker Desktop

A paid VPS is not required for a local test. Install Ubuntu 24.04 under WSL2, enable Docker Desktop's **Resources → WSL integration → Ubuntu-24.04** option, and verify that `docker run --rm hello-world` works inside Ubuntu.

1. Install Git and the Go launcher, then clone the repository:

   ```bash
   sudo apt update
   sudo apt install -y git golang-go
   cd ~
   git clone https://github.com/selimstone/deploypilot.git
   cd deploypilot
   ```

   The repository declares Go 1.26 in `go.mod`; with Go's automatic toolchain selection enabled, the Go command downloads the declared toolchain when needed.

2. After the Control Plane is online and an Agent one-time token has been created in the dashboard, build the Agent:

   ```bash
   mkdir -p bin
   go build -trimpath -ldflags="-s -w" -o bin/deploypilot-agent ./cmd/agent
   ```

3. Install the systemd unit and create `/etc/deploypilot/agent.env` using the settings shown in the previous section. For the WSL2 service account, grant membership in the existing `docker` group. The service unit does not require a `docker.service` unit because Docker Desktop provides the daemon outside the Ubuntu distribution.

4. For the one-app live test, run Cloudflare Quick Tunnel in a separate Ubuntu terminal:

   ```bash
   cloudflared tunnel --url http://localhost:18080
   ```

   Copy its generated HTTPS origin into `AGENT_PUBLIC_BASE_URL`. Configure the test project with container port `3000` and host port `18080`. Keep the tunnel process running during the live test.

WSL2 is a development/test host, not a 24/7 VPS: the Agent stops when Windows or Docker Desktop is shut down, suspended, or disconnected.

## Deploy an application

1. Add a project manually with its public GitHub URL, or import a public/private repository through the installed GitHub App.
2. Ensure the repository has a root-level `Dockerfile` and the app listens on its container port (default `3000`).
3. Wait until the agent has checked in; the Servers page shows the last heartbeat.
4. Open **Deployments**, select the project, and provide a 7–64 character hexadecimal commit SHA and branch.
5. The Control Plane queues the task for a recently active agent. The agent checks out that exact commit, builds the image, replaces the running project container and checks the configured health path.
6. A successful health check marks the deployment healthy and records the generated application URL. If the new container fails health checks, the agent removes it and restarts the previous container.

Projects default to container port `3000`, host port `0` (Docker dynamically selects a host port), and health path `/`. These values can be configured when creating or importing a project and edited later in the Projects table. Dynamic host ports require an appropriate firewall policy; a reverse proxy is recommended.

## Rollback

Open a deployment that has a previous healthy version and choose **Roll back**. The Control Plane queues a rollback task. The agent starts the previous healthy container and checks its health endpoint. If the restored container fails, the agent restarts the container that was active before the rollback.

## API overview

Project/deployment endpoints require `Authorization: Bearer <ADMIN_API_KEY>`. Agent administration additionally requires `X-Registration-Secret: <AGENT_REGISTRATION_SECRET>`. Agent runtime endpoints use `Authorization: Bearer <ONE_TIME_AGENT_TOKEN>`.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/healthz` | Process health |
| GET | `/readyz` | Database readiness |
| GET / POST | `/api/v1/projects` | List / create projects |
| GET / DELETE | `/api/v1/projects/{id}` | Read / delete project |
| PATCH | `/api/v1/projects/{id}` | Update container/host port and health check path |
| GET | `/api/v1/github/installations` | List DeployPilot GitHub App installations |
| GET | `/api/v1/github/installations/{id}/repositories` | List repositories available to an installation |
| POST | `/api/v1/github/projects` | Import an installed GitHub repository |
| GET / POST | `/api/v1/projects/{id}/deployments` | List / queue deployments |
| GET | `/api/v1/deployments/{id}` | Deployment details |
| GET | `/api/v1/deployments/{id}/logs` | Deployment logs |
| POST | `/api/v1/deployments/{id}/rollback` | Queue rollback |
| POST | `/api/v1/agents/register` | Register an agent |
| GET | `/api/v1/agents` | List agents |
| DELETE | `/api/v1/agents/{id}` | Revoke an agent |
| GET | `/api/v1/agents/me` | Agent identity / heartbeat |
| POST | `/api/v1/agents/tasks/claim` | Claim a task (204 when empty) |
| POST | `/api/v1/agents/tasks/{id}/start` | Start leased task |
| POST | `/api/v1/agents/tasks/{id}/heartbeat` | Renew lease |
| POST | `/api/v1/agents/tasks/{id}/result` | Report task result |
| POST | `/api/v1/agents/tasks/{id}/github-token` | Request a short-lived installation token for the running task (Agent only) |

## Automated verification

GitHub Actions runs backend race tests against PostgreSQL 17, static analysis, both Go binary builds, the Control Plane Docker image build and the dashboard production build. Unit tests cover GitHub App JWT signing, installation-token requests, private-repository pagination and the App API/Agent credential access checks.

The separate [DeployPilot test application](https://github.com/selimstone/deploypilot-test) also has an ephemeral end-to-end workflow. It provisions PostgreSQL on a temporary GitHub-hosted Ubuntu runner, starts the real Control Plane and Agent, builds and runs the test repository with Docker, performs two deployments, queues rollback to the prior healthy container, and verifies the restored `/health` endpoint.

- [Main repository CI](https://github.com/selimstone/deploypilot/actions/workflows/ci.yml)
- [Latest successful GitHub App end-to-end deployment and rollback run](https://github.com/selimstone/deploypilot-test/actions/runs/51435773352)
- [Latest successful test application container smoke checks](https://github.com/selimstone/deploypilot-test/actions/runs/51435773424)

The ephemeral workflow verifies the deployment lifecycle on a temporary runner. It does **not** replace a persistent VPS, public DNS/TLS, firewall configuration, durable storage or a production security review. A separate [persistent live-test workflow](https://github.com/selimstone/deploypilot-test/blob/main/.github/workflows/deploypilot-live-test.yml) is provided for a future hosted Control Plane and Agent.

## Development checks

```bash
gofmt -w cmd internal
go test -race ./...
go vet ./...
go build ./cmd/control-plane
go build ./cmd/agent
```

Dashboard:

```bash
cd apps/dashboard
npm ci
npm run build
```

GitHub Actions runs Go tests, vet, builds both binaries and the Control Plane Docker image, and builds the dashboard.

## License

MIT — see [LICENSE](LICENSE).
