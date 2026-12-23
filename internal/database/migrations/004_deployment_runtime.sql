ALTER TABLE projects
 ADD COLUMN IF NOT EXISTS container_port INTEGER NOT NULL DEFAULT 3000,
 ADD COLUMN IF NOT EXISTS host_port INTEGER NOT NULL DEFAULT 0,
 ADD COLUMN IF NOT EXISTS health_check_path VARCHAR(255) NOT NULL DEFAULT '/';
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_container_port_check;
ALTER TABLE projects ADD CONSTRAINT projects_container_port_check CHECK (container_port BETWEEN 1 AND 65535);
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_host_port_check;
ALTER TABLE projects ADD CONSTRAINT projects_host_port_check CHECK (host_port BETWEEN 0 AND 65535);
ALTER TABLE deployments
 ADD COLUMN IF NOT EXISTS agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
 ADD COLUMN IF NOT EXISTS container_name VARCHAR(120),
 ADD COLUMN IF NOT EXISTS public_url TEXT,
 ADD COLUMN IF NOT EXISTS error TEXT,
 ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
 ADD COLUMN IF NOT EXISTS finished_at TIMESTAMPTZ,
 ADD COLUMN IF NOT EXISTS rollback_of UUID REFERENCES deployments(id) ON DELETE SET NULL;
CREATE TABLE IF NOT EXISTS deployment_logs (
 id BIGSERIAL PRIMARY KEY,
 deployment_id UUID NOT NULL REFERENCES deployments(id) ON DELETE CASCADE,
 level VARCHAR(12) NOT NULL DEFAULT 'info' CHECK (level IN ('debug','info','warn','error')),
 message TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_deployment_logs_deployment_created ON deployment_logs(deployment_id,created_at DESC);
