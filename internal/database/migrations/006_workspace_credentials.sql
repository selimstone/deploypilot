CREATE TABLE IF NOT EXISTS workspace_credentials (
    credential_type TEXT PRIMARY KEY
        CHECK (credential_type IN ('admin_api_key', 'agent_registration_secret')),
    secret_hash CHAR(64) NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
