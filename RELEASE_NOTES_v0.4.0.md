# DeployPilot v0.4.0 — Workspace Credential Management

DeployPilot v0.4.0 adds a secure, integrated credential lifecycle to the dashboard and Control Plane. Workspace owners can now rotate the Admin Key and create, rotate, or revoke the Agent Registration Secret without editing environment variables for every routine credential change.

## Highlights

### Developer Center
- Added a dedicated API & Credentials section to the dashboard.
- Added one-time Admin Key generation and rotation.
- Added one-time Agent Registration Secret generation, rotation, and revocation.
- Added copy controls, credential status, security notices, and a guided first-run checklist.
- Added direct dashboard navigation at `/#developer-center`.

### Control Plane security
- Generate 256-bit random credentials using Go's cryptographic random source.
- Store only SHA-256 hashes in PostgreSQL; raw values are returned once with `Cache-Control: no-store`.
- Make the database-managed Admin Key authoritative after rotation, invalidating the previous bootstrap key.
- Restrict the Agent Registration Secret to new Agent enrollment.
- Require the Admin Key for workspace and Agent management operations.
- Preserve individual Agent Tokens for Agent runtime authentication.
- Add shared database-backed throttling to credential mutation endpoints.

### Documentation
- Added dedicated Admin Key and Agent Registration Secret guides.
- Added a credential quick-start guide and public Developer Center documentation.
- Added canonical URLs, indexable documentation metadata, robots sitemap reference, and an XML sitemap.
- Updated README, environment examples, API endpoint reference, and changelog.

## Upgrade and security notes

- A fresh installation still needs independently generated server-side bootstrap values for `ADMIN_API_KEY` and `AGENT_REGISTRATION_SECRET`. Connect the dashboard with the Admin Key first; the registration secret can be left blank and generated in Developer Center.
- After Admin Key rotation, the new database hash is authoritative and the old environment bootstrap key is no longer accepted.
- Revoking the Agent Registration Secret blocks new Agent enrollments. Already registered Agents continue to work with their individual Agent Tokens.
- Agent registration now requires both `Authorization: Bearer <ADMIN_API_KEY>` and `X-Registration-Secret: <AGENT_REGISTRATION_SECRET>`.
- DeployPilot remains a single-workspace self-hosted system; this release does not add multi-tenant user accounts or per-user credential isolation.
- Keep bootstrap credentials and generated values in a password manager or secret store. Never expose them through frontend build variables, URLs, source control, or logs.

## Verification

CI runs Go race tests and migration/integration tests, static analysis, Go binary builds, Control Plane Docker image build, Docker Compose validation, and the dashboard production build.
