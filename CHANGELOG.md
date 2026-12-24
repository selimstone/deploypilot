# Changelog

## 0.4.0 — Workspace credential management

- Added a Developer Center for workspace Admin Key and Agent Registration Secret lifecycle management.
- Added cryptographically secure credential generation, SHA-256 hash-only persistence, one-time display, rotation and registration-secret revocation.
- Separated workspace administration, Agent enrollment and individual Agent runtime authentication.
- Added rate-limited credential mutations and explicit Admin Key checks for Agent management routes.
- Added responsive credential management UI and dedicated SEO-ready setup guides.


## 0.3.0 — GitHub integration and deployment runtime

- Added optional GitHub App installation support and repository import, including short-lived installation tokens for deployment checkouts.
- Added project-level container port, host port and HTTP health-check configuration.
- Improved Agent task handling with leased polling, heartbeats, retry limits and recovery of the previous healthy container when a replacement fails.
- Added deployment logs, public application URLs and rollback controls.
- Added agent rename controls and dashboard interaction polish.
- Fixed source checkout to clone the repository before resolving the requested commit, supporting abbreviated commit SHAs that are not advertised as remote refs.
- Verified a live deployment from a public GitHub repository: Docker image build, container startup, public HTTP response and a successful `/health` check.
- Updated dashboard metadata, favicon, responsive browser identity and release version.

## 0.2.0 — Agent-driven deployments

- Added admin API bearer authentication and explicit CORS origins.
- Added one-time Agent registration, hashed credentials and revocation.
- Added PostgreSQL-backed leased task polling with retries and heartbeats.
- Added Docker image builds, health-checked container replacement and previous-container rollback.
- Added deployment log events, public application URLs and the first operational dashboard.
- Added systemd service examples, Docker Compose configuration and Go CI checks.

## 0.1.0 — Initial foundation

- Established the DeployPilot repository and initial control-plane foundation.

## Scope

DeployPilot is a single-workspace self-hosted control plane. It does not currently provide multi-tenant isolation, build sandboxing, registry push, application environment-secret injection, automatic DNS management or built-in TLS termination. See the README for deployment safety and network requirements.
