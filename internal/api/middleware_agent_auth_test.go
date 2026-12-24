package api

import "testing"

func TestIsAgentAdminAuthExemptPath(t *testing.T) {
	const agentID = "123e4567-e89b-12d3-a456-426614174000"
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "agent identity uses agent token", path: "/api/v1/agents/me", want: true},
		{name: "agent task claim uses agent token", path: "/api/v1/agents/tasks/claim", want: true},
		{name: "agent start uses agent token", path: "/api/v1/agents/tasks/" + agentID + "/start", want: true},
		{name: "agent heartbeat uses agent token", path: "/api/v1/agents/tasks/" + agentID + "/heartbeat", want: true},
		{name: "agent result uses agent token", path: "/api/v1/agents/tasks/" + agentID + "/result", want: true},
		{name: "agent events use agent token", path: "/api/v1/agents/tasks/" + agentID + "/events", want: true},
		{name: "GitHub token uses agent token", path: "/api/v1/agents/tasks/" + agentID + "/github-token", want: true},
		{name: "registration still requires Admin Key", path: "/api/v1/agents/register", want: false},
		{name: "agent inventory still requires admin auth", path: "/api/v1/agents", want: false},
		{name: "agent management still requires admin auth", path: "/api/v1/agents/" + agentID, want: false},
		{name: "unknown agent action is not exempt", path: "/api/v1/agents/" + agentID + "/rename", want: false},
		{name: "malformed task id is not exempt", path: "/api/v1/agents/tasks/not-a-uuid/start", want: false},
		{name: "project API still requires admin auth", path: "/api/v1/projects", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAgentAdminAuthExemptPath(tt.path); got != tt.want {
				t.Fatalf("isAgentAdminAuthExemptPath(%q) = %t, want %t", tt.path, got, tt.want)
			}
		})
	}
}
