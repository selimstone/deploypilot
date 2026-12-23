ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS github_installation_id BIGINT NOT NULL DEFAULT 0;

ALTER TABLE projects
    DROP CONSTRAINT IF EXISTS projects_github_installation_id_check;

ALTER TABLE projects
    ADD CONSTRAINT projects_github_installation_id_check
    CHECK (github_installation_id >= 0);

CREATE INDEX IF NOT EXISTS idx_projects_github_installation_id
    ON projects(github_installation_id)
    WHERE github_installation_id > 0;
