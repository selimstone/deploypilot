package agent

import (
	"strings"
	"testing"
)

func TestValidGitHubTokenSupportsLegacyAndStatelessFormats(t *testing.T) {
	legacy := "ghs_" + strings.Repeat("A", 36)
	stateless := "ghs_12345678901234567890_" +
		strings.Repeat("a", 170) + "." +
		strings.Repeat("b", 170) + "." +
		strings.Repeat("c", 170)

	if len(legacy) != 40 {
		t.Fatalf("legacy fixture length = %d, want 40", len(legacy))
	}
	if len(stateless) <= 512 {
		t.Fatalf("stateless fixture length = %d, want more than 512", len(stateless))
	}

	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{name: "legacy installation token", token: legacy, want: true},
		{name: "stateless JWT installation token", token: stateless, want: true},
		{name: "missing token", token: "", want: false},
		{name: "too short", token: "ghs_short", want: false},
		{name: "wrong token type", token: "ghp_" + strings.Repeat("A", 40), want: false},
		{name: "contains whitespace", token: legacy + " ", want: false},
		{name: "contains URL delimiter", token: legacy + "/", want: false},
		{name: "exceeds defensive maximum", token: "ghs_" + strings.Repeat("a", 8189), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validGitHubToken(tt.token); got != tt.want {
				t.Fatalf("validGitHubToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
