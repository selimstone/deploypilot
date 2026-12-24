package api

import "testing"

func TestIsAgentAdminAuthExemptPath(t *testing.T) {
	const agentID = "123e4567-e89b-12d3-a456-426614174000"
	allowed := []string{
		"/api/v1/agents/register",
		"/api/v1/agents/me",
		"/api/v1/agents/tasks/claim",
		"/api/v1/agents/tasks/" + agentID + "/start",
		"/api/v1/agents/tasks/" + agentID + "/heartbeat",
		"/api/v1/agents/tasks/" + agentID + "/result",
		"/api/v1/agents/tasks/" + agentID + "/events",
		"/api/v1/agents/tasks/" + agentID + "/github-token",
	}
	for _, path := range allowed {
		if !isAgentAdminAuthExemptPath(path) {
			t.Errorf("expected Agent-specific authentication path to bypass workspace Admin Key middleware: %s", path)
		}
	}
	protected := []string{
		"/api/v1/agents",
		"/api/v1/agents/" + agentID,
		"/api/v1/agents/" + agentID + "/rename",
		"/api/v1/agents/tasks/not-a-uuid/start",
		"/api/v1/projects",
	}
	for _, path := range protected {
		if isAgentAdminAuthExemptPath(path) {
			t.Errorf("workspace management path must require Admin Key: %s", path)
		}
	}
}
