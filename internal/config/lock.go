package config

import (
	"fmt"
	"time"
)

const ProjectLockWaitSecondsKey = "lock.project_wait_seconds"

// ProjectLockWait returns the bounded waiting time for the project lock.
// Zero means the caller keeps waiting until its context is cancelled.
func (c *Config) ProjectLockWait() (time.Duration, error) {
	seconds, err := c.Int(ProjectLockWaitSecondsKey)
	if err != nil {
		return 0, err
	}
	if seconds < 0 {
		return 0, fmt.Errorf("configuration value %q must not be negative", ProjectLockWaitSecondsKey)
	}
	return time.Duration(seconds) * time.Second, nil
}

func validateLockValues(values map[string]any) error {
	candidate := Default()
	candidate.apply(values, "validate")
	_, err := candidate.ProjectLockWait()
	return err
}
