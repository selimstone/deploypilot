package deployments

import "testing"

func TestValidTransitions(t *testing.T) {
	tests := [][2]Status{
		{StatusPending, StatusQueued},
		{StatusQueued, StatusBuilding},
		{StatusBuilding, StatusBuilt},
		{StatusBuilt, StatusDeploying},
		{StatusDeploying, StatusHealthy},
		{StatusDeploying, StatusRollingBack},
		{StatusFailed, StatusRollingBack},
		{StatusRollingBack, StatusRolledBack},
	}
	for _, tt := range tests {
		if err := ValidateTransition(tt[0], tt[1]); err != nil {
			t.Errorf("expected %s -> %s to be valid: %v", tt[0], tt[1], err)
		}
	}
}

func TestInvalidTransitions(t *testing.T) {
	tests := [][2]Status{
		{StatusPending, StatusHealthy},
		{StatusQueued, StatusDeploying},
		{StatusBuilding, StatusHealthy},
		{StatusHealthy, StatusBuilding},
		{StatusRolledBack, StatusDeploying},
		{StatusFailed, StatusHealthy},
	}
	for _, tt := range tests {
		if err := ValidateTransition(tt[0], tt[1]); err == nil {
			t.Errorf("expected %s -> %s to be invalid", tt[0], tt[1])
		}
	}
}
