# Changelog

## Unreleased — GitHub App and project runtime controls

- Added project-specific container port, host port and health-check path settings, including create/import forms and edit controls.
- Added ten-second dashboard refresh for deployment and Agent state.
- Added optional GitHub App RS256 JWT authentication, installation listing and repository pagination.
- Added GitHub App repository import for selected installations.
- Added short-lived installation-token requests scoped to the Agent's active deployment task.
- Added private GitHub repository checkout using temporary credential files outside the Docker build context; credentials are removed immediately after source checkout.
- Added migration linking projects to GitHub App installations.
- Added regression/integration tests for App configuration, repository import, installation credentials and Agent authorization.

## 0.2.0 — Agent-driven deployments

- Added admin API bearer authentication and explicit CORS origins.
- Added one-time VPS agent registration, hashed credentials and revocation.
- Added PostgreSQL-backed leased task polling with retries and heartbeats.
- Added a Go agent that checks out public GitHub commits and builds Docker images.
- Added health-checked container replacement and previous-container rollback.
- Added deployment log events and public application URLs.
- Connected the dashboard Servers page, credential settings and deployment details.
- Added systemd service example, Docker Compose secrets and Go 1.26 CI checks.

### Scope

DeployPilot remains a single-workspace self-hosted control plane. It supports public GitHub repositories by default and private repositories when the optional GitHub App is correctly configured and installed. It does not yet provide multi-tenant isolation, build sandboxing, registry push, application environment-secret injection, automatic DNS, or built-in TLS termination. See README for deployment safety and network requirements.
