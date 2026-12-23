# Changelog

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

This release supports trusted public GitHub repositories with a root Dockerfile. It does not include private repositories, build sandboxing, registry push, application secret injection, multi-tenant isolation, custom-domain routing or built-in TLS termination. See README for deployment safety and network requirements.
