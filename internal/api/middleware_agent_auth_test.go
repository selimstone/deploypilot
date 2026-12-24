package api

import "testing"

func TestIsAgentAdminAuthExemptPath(t *testing.T) {
	const agentID = "50ce44dd-0fa4-4284-8157-ad4e53d487d1"

	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "registration uses its own secret", path: "/api/v1/agents/register", want: true},
		{name: "agent identity uses agent token", path: "/api/v1/agents/me", want: true},
		{name: "agent task claim uses agent token", path: "/api/v1/agents/tasks/claim", want: true},
		{name: "agent heartbeat uses agent token", path: "/api/v1/agents/" + agentID + "/heartbeat", want: true},
		{name: "agent inventory still requires admin auth", path: "/api/v1/agents", want: false},
		{name: "agent management still requires admin auth", path: "/api/v1/agents/" + agentID, want: false},
		{name: "unknown agent action is not exempt", path: "/api/v1/agents/" + agentID + "/rename", want: false},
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
