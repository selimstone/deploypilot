package deployments

import "fmt"

type Status string

const (
	StatusPending     Status = "pending"
	StatusQueued      Status = "queued"
	StatusBuilding    Status = "building"
	StatusBuilt       Status = "built"
	StatusDeploying   Status = "deploying"
	StatusHealthy     Status = "healthy"
	StatusFailed      Status = "failed"
	StatusRollingBack Status = "rolling_back"
	StatusRolledBack  Status = "rolled_back"
)

var transitions = map[Status][]Status{
	StatusPending:     {StatusQueued, StatusFailed},
	StatusQueued:      {StatusBuilding, StatusFailed},
	StatusBuilding:    {StatusBuilt, StatusFailed},
	StatusBuilt:       {StatusDeploying, StatusFailed},
	StatusDeploying:   {StatusHealthy, StatusFailed, StatusRollingBack},
	StatusHealthy:     {},
	StatusFailed:      {StatusRollingBack},
	StatusRollingBack: {StatusRolledBack, StatusFailed},
	StatusRolledBack:  {},
}

func CanTransition(from, to Status) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

func ValidateTransition(from, to Status) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("invalid deployment transition: %s -> %s", from, to)
	}
	return nil
}
