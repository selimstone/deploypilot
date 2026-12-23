CREATE TABLE IF NOT EXISTS agent_tasks (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
 task_type VARCHAR(60) NOT NULL CHECK (task_type IN ('agent.ping','deployment.deploy','deployment.rollback')),
 payload JSONB NOT NULL DEFAULT '{}'::jsonb,
 status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','leased','running','succeeded','failed','cancelled')),
 attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
 max_attempts INTEGER NOT NULL DEFAULT 3 CHECK (max_attempts BETWEEN 1 AND 10),
 lease_expires_at TIMESTAMPTZ,
 result JSONB,
 error TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 started_at TIMESTAMPTZ,
 completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_agent_tasks_agent_status ON agent_tasks(agent_id,status,created_at);
CREATE INDEX IF NOT EXISTS idx_agent_tasks_queued ON agent_tasks(created_at) WHERE status='queued';
CREATE INDEX IF NOT EXISTS idx_agent_tasks_lease ON agent_tasks(lease_expires_at) WHERE status IN ('leased','running');
