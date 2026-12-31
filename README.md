# DeployPilot

**Read this in: [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md)**

**A self-hosted deployment control plane for building and running applications with Docker.**

DeployPilot connects a web dashboard and Go-based Control Plane to one or more lightweight Go Agents. The Control Plane queues deployment tasks; an Agent checks out the requested GitHub commit, builds a Docker image, replaces the running container, performs an HTTP health check and reports the result.

<p align="left">
  <a href="https://deploypilot-dashboard.vercel.app/">Live Dashboard</a> ·
  <a href="https://deploypilot-control-plane.vercel.app/healthz">Control Plane Health</a> ·
  <a href="https://github.com/selimstone/deploypilot-test">Test Application</a>
</p>

> DeployPilot is an actively developed, single-workspace project. The hosted dashboard and Control Plane are available for demonstration; deployment Agents run on machines you control.

<p align="center">
  <a href="https://github.com/sponsors/selimstone">
    <img src="https://img.shields.io/badge/Sponsor-Selim%20on%20GitHub-ea4aaa?style=for-the-badge&logo=githubsponsors&logoColor=white" alt="Sponsor on GitHub" />
  </a>
</p>

## Highlights

- **Agent-driven deployments** — outbound polling, task leases, heartbeats and retry handling.
- **Docker build and run** — build from a repository-root Dockerfile and start the resulting container.
- **GitHub integration** — public repository checkout, plus optional GitHub App installation and private repository access.
- **Runtime configuration** — configure container port, host port and HTTP health-check path per project.
- **Health-aware replacement** — verify a new container before marking a deployment healthy; recover the previous healthy container if the replacement fails.
- **Deployment visibility** — project history, task status, operational logs and published application URL.
- **Rollback** — queue restoration of a previous healthy deployment.
- **Self-hosted Agent** — run on a Linux host or Windows 11 with WSL2 and Docker Desktop.

## Architecture and data flow

```mermaid
flowchart LR
    Dashboard[React + TypeScript Dashboard] -->|HTTPS / admin API key| CP[Go Control Plane]
    CP <--> DB[(PostgreSQL<br/>projects, agents, tasks, deployments, logs)]
    CP -->|GitHub App API| GitHub[GitHub repositories]
    Agent[Go Agent] -->|Outbound HTTPS polling, heartbeat, task result| CP
    Agent -->|Checkout requested commit| GitHub
    Agent --> Build[Build Docker image]
    Build --> Replace[Replace running container]
    Replace --> Health[HTTP health check]
    Health -->|Deployment status and logs| Agent
    Agent -->|Result and logs| CP
    Dashboard <-->|Projects, deployments, logs| CP
```

Agents initiate outbound connections to the Control Plane; they do not expose an inbound Agent API listener. Docker access is effectively root access on the Agent host, so run Agents only on machines you control.

## Technology

| Area | Technologies |
|---|---|
| Control Plane and Agent | Go 1.26+, net/http |
| Dashboard | React 18, TypeScript, Vite |
| Database | PostgreSQL 15+ |
| Application runtime | Docker Engine, Docker Compose |
| Source integration | Git, GitHub App API |
| Hosting | Vercel Control Plane and Dashboard, Neon PostgreSQL |
| Agent service | Linux systemd; WSL2 + Docker Desktop supported |

## Live services

- **Dashboard:** [deploypilot-dashboard.vercel.app](https://deploypilot-dashboard.vercel.app/)
- **Control Plane health:** [deploypilot-control-plane.vercel.app/healthz](https://deploypilot-control-plane.vercel.app/healthz)
- **Control Plane readiness:** [deploypilot-control-plane.vercel.app/readyz](https://deploypilot-control-plane.vercel.app/readyz)
- **Source repository:** [github.com/selimstone/deploypilot](https://github.com/selimstone/deploypilot)
- **Test application:** [github.com/selimstone/deploypilot-test](https://github.com/selimstone/deploypilot-test)

The dashboard is an operational interface, not a public marketing site. It requires valid Control Plane credentials. Search engines are therefore instructed not to index the dashboard.

## Requirements

### Control Plane

- Go 1.26+ for local builds
- PostgreSQL 15+
- Docker Engine and Docker Compose
- Node.js 22+ and npm for the dashboard
- HTTPS reverse proxy for remote or production access

### Agent host

- Linux with Git and Docker Engine, or Windows 11 with WSL2 and Docker Desktop
- Network access to the Control Plane and GitHub
- A public hostname or an HTTPS tunnel for externally reachable application URLs

## Quick start — Control Plane

1. Clone the repository and enter the project directory:

   ```bash
   git clone https://github.com/selimstone/deploypilot.git
   cd deploypilot
   ```

2. Create the environment file:

   ```bash
   cp .env.example .env
   ```

3. Generate the required independent secrets:

   ```bash
   openssl rand -hex 32  # POSTGRES_PASSWORD
   openssl rand -hex 32  # ADMIN_API_KEY
   ```

4. Set `POSTGRES_PASSWORD` and `ADMIN_API_KEY` in `.env`. `AGENT_REGISTRATION_SECRET` is optional: you can leave it blank and generate it after connecting from Dashboard → Developer Center. If you set a bootstrap registration secret, it must be a separate random value. Set `DASHBOARD_ORIGINS` to the exact browser origin(s), comma-separated. Never expose the Admin Key in a `VITE_*` variable.

5. Start PostgreSQL and the Control Plane:

   ```bash
   docker compose up --build -d
   ```

   The API listens on port `8080` by default. Database migrations run at startup. Put an HTTPS reverse proxy in front of the API before exposing it remotely.

### Optional — GitHub App

To import private repositories, configure `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_BASE64` and `GITHUB_APP_SLUG` in the server-side Control Plane environment. Configure the GitHub App with repository Contents read-only permission and install it on the repositories you want to import.

The private key must remain in a server-side environment variable or secret store. Never commit it or expose it through a `VITE_*` variable. The GitHub App integration is not GitHub user login or OAuth.

## Run the dashboard locally

```bash
cd apps/dashboard
npm ci
```

Copy `apps/dashboard/.env.example` to `.env.local` and set `VITE_API_URL` to the Control Plane URL.

```bash
npm run dev
npm run build
```

Open the local Vite URL shown in the terminal (port `5173` by default). Enter the Control Plane `ADMIN_API_KEY` in Dashboard Settings. The registration secret is optional during initial connection. The dashboard stores these credentials in the current browser session only. The registration secret may be left blank during the initial connection and generated later from **Developer Center**.

## Developer Center — workspace credentials

After connecting with the bootstrap `ADMIN_API_KEY`, open **Developer Center** in the dashboard to rotate the workspace Admin Key and create, rotate or revoke the Agent Registration Secret. New values are generated with the operating system cryptographic random source, stored as SHA-256 hashes in PostgreSQL and returned only once. Rotating the Admin Key invalidates the previous key, including the environment bootstrap value. Revoking the registration secret blocks new Agent enrollments but does not affect already registered Agents.

The initial bootstrap `ADMIN_API_KEY` must be generated by the Control Plane operator and set as a server-side environment variable. `AGENT_REGISTRATION_SECRET` is optional at startup and can be generated in Developer Center after connecting. If you configure a bootstrap registration secret, use a separate value. Do not put either credential in a `VITE_*` variable or in an Agent environment file.

Guides: [Developer Center](https://deploypilot-dashboard.vercel.app/#developer-center) · [Developer docs](https://deploypilot-dashboard.vercel.app/docs/index.html) · [Admin Key](https://deploypilot-dashboard.vercel.app/docs/admin-key.html) · [Agent Registration Secret](https://deploypilot-dashboard.vercel.app/docs/agent-registration-secret.html) · [Credential quick start](https://deploypilot-dashboard.vercel.app/docs/quickstart.html).

## Register a Linux Agent

1. In the dashboard, open **Servers → Register agent** and copy the one-time token. It is displayed only once.
2. Build the Agent from the repository root:

   ```bash
   go build -trimpath -ldflags="-s -w" -o deploypilot-agent ./cmd/agent
   ```

3. Install Git and Docker Engine on the Agent host. Create a dedicated service account and grant it Docker access. Docker access is effectively root access on that host.
4. Create a root-readable environment file at `/etc/deploypilot/agent.env`:

   ```ini
   CONTROL_PLANE_URL=https://control.example.com
   AGENT_TOKEN=PASTE_THE_ONE_TIME_TOKEN
   AGENT_PUBLIC_HOST=deploy.example.com
   AGENT_NAME=production-agent-1
   AGENT_POLL_INTERVAL=5s
   AGENT_WORK_DIR=/var/lib/deploypilot
   ```

   Use either `AGENT_PUBLIC_HOST` or `AGENT_PUBLIC_BASE_URL`. The latter must be an HTTPS origin without a port or path and is intended for a single-origin tunnel setup. Keep the token out of shell history and logs.

5. Install the binary and systemd service:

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

The Agent polls for work every five seconds by default and renews its task lease during longer builds and deployments.

## Windows 11 — WSL2 and Docker Desktop

A paid VPS is not required for local testing. Install Ubuntu 24.04 under WSL2, enable **Docker Desktop → Settings → Resources → WSL Integration** for that distribution, and verify that `docker run --rm hello-world` works inside Ubuntu.

Build the Agent as shown above, install the systemd unit, and configure `/etc/deploypilot/agent.env`. Docker Desktop supplies the Docker daemon outside the Ubuntu distribution, so the Agent service does not need a local `docker.service` unit.

For a single-app Cloudflare Quick Tunnel test:

1. Set the project's host port to a fixed free port, such as `18080`.
2. Start the tunnel in a separate terminal, targeting that host port:

   ```bash
   cloudflared tunnel --url http://localhost:18080
   ```

3. Set the generated HTTPS origin as `AGENT_PUBLIC_BASE_URL` and restart the Agent service.
4. Keep the tunnel process running while testing. Quick Tunnel URLs are temporary and change when the tunnel restarts.

If Docker assigns a dynamic host port (`host_port: 0`), target the actual mapped port reported by `docker ps` instead. A WSL2 Agent is a development/test host, not an always-on VPS; it stops when Windows or Docker Desktop is shut down or suspended.

## Deploy an application

1. Add a project with its public GitHub URL, or import an installed repository through the optional GitHub App.
2. Ensure the repository contains a root-level `Dockerfile` and that the application listens on its configured container port (default `3000`).
3. Wait for an Agent heartbeat in the Servers page.
4. Open **Deployments**, select the project, and enter the requested branch and a 7–64 character hexadecimal commit SHA.
5. The Control Plane queues the task. The Agent checks out the requested commit, builds the Docker image, starts the container and probes the configured health-check path.
6. A successful probe marks the deployment healthy and records its application URL.

Projects default to container port `3000`, host port `0` (Docker chooses a free host port) and health-check path `/`. Set a fixed host port when a tunnel or reverse proxy needs a stable upstream. Configure firewall rules carefully before exposing applications.

## Rollback and deployment behavior

Use **Roll back** on a deployment with a previous healthy version to queue restoration. The Agent starts the previous container and verifies its health. If restoration fails, it attempts to restart the container that was active before the rollback.

Container replacement is health-checked but is not a zero-downtime rolling deployment. A short interruption may occur while the replacement is started and verified.

## API overview

All workspace administration endpoints, including Agent listing, rename and revocation, require `Authorization: Bearer <ADMIN_API_KEY>`. The `POST /api/v1/agents/register` endpoint additionally requires `X-Registration-Secret: <AGENT_REGISTRATION_SECRET>`. Agent runtime endpoints use the individual one-time Agent token.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/healthz` | Control Plane process health |
| GET | `/readyz` | Database readiness |
| GET / POST | `/api/v1/projects` | List / create projects |
| PATCH | `/api/v1/projects/{id}` | Update runtime settings |
| GET / POST | `/api/v1/projects/{id}/deployments` | List / queue deployments |
| GET | `/api/v1/deployments/{id}` | Deployment details |
| GET | `/api/v1/deployments/{id}/logs` | Deployment logs |
| POST | `/api/v1/deployments/{id}/rollback` | Queue rollback |
| POST | `/api/v1/agents/register` | Register an Agent |
| GET | `/api/v1/agents` | List Agents |
| DELETE | `/api/v1/agents/{id}` | Revoke an Agent |
| GET | `/api/v1/agents/me` | Agent identity and heartbeat |

The optional GitHub App routes are available under `/api/v1/github`.

Credential management routes (all require the Admin Key):

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/api/v1/credentials` | Credential configuration status (never returns secret values) |
| POST | `/api/v1/credentials/admin-key/rotate` | Generate and activate a new Admin Key |
| POST | `/api/v1/credentials/agent-registration-secret/rotate` | Generate and activate a new Agent Registration Secret |
| DELETE | `/api/v1/credentials/agent-registration-secret` | Revoke new Agent enrollment until a replacement is generated |

Credential mutation endpoints are database-rate-limited. New values are returned once and are never retrievable later.

## Verification

The repository CI workflow runs Go tests, static analysis, builds both Go binaries and the Control Plane Docker image, and builds the dashboard.

The separate [DeployPilot test application](https://github.com/selimstone/deploypilot-test) exercises the deployment lifecycle. A manual live smoke test has also verified a public-repository checkout, Docker image build, running container, external HTTP response and successful `/health` endpoint through a WSL2 Agent and Cloudflare Quick Tunnel.

- [Repository CI](https://github.com/selimstone/deploypilot/actions/workflows/ci.yml)
- [Test application](https://github.com/selimstone/deploypilot-test)

## Development checks

From the repository root:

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

## Contributing

Issues and focused pull requests are welcome. Before opening a pull request, run the Go and dashboard checks above, describe the behavior changed, and include reproduction steps for bug fixes. Do not include credentials, private keys, tokens or production environment files in commits.

## License

MIT. See [LICENSE](LICENSE).