CREATE TABLE IF NOT EXISTS workspace_credentials (
    credential_type TEXT PRIMARY KEY
        CHECK (credential_type IN ('admin_api_key', 'agent_registration_secret')),
    secret_hash TEXT NOT NULL CHECK (length(secret_hash) = 64),
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
