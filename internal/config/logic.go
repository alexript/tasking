package config

import (
	"fmt"
	"time"

	"github.com/alexript/tasking/internal/logic"
)

// Logic limits keys bound the embedded business-logic interpreter. Every
// value accepts 0 to disable its limit; negative values are rejected.
const (
	logicLimitCallTimeoutKey = "logic.limits.call_timeout_ms"
	logicLimitMaxStepsKey    = "logic.limits.max_steps"
	logicLimitMaxDepthKey    = "logic.limits.max_depth"
	logicLimitMaxMemoryKey   = "logic.limits.max_memory_bytes"
)

// LogicLimits returns the execution limits of the embedded logic
// interpreter. A zero field means the limit is disabled.
func (c *Config) LogicLimits() (logic.Limits, error) {
	timeoutMS, err := c.Int(logicLimitCallTimeoutKey)
	if err != nil {
		return logic.Limits{}, err
	}
	if timeoutMS < 0 {
		return logic.Limits{}, fmt.Errorf("configuration value %q must not be negative", logicLimitCallTimeoutKey)
	}
	steps, err := c.Int(logicLimitMaxStepsKey)
	if err != nil {
		return logic.Limits{}, err
	}
	if steps < 0 {
		return logic.Limits{}, fmt.Errorf("configuration value %q must not be negative", logicLimitMaxStepsKey)
	}
	depth, err := c.Int(logicLimitMaxDepthKey)
	if err != nil {
		return logic.Limits{}, err
	}
	if depth < 0 {
		return logic.Limits{}, fmt.Errorf("configuration value %q must not be negative", logicLimitMaxDepthKey)
	}
	memory, err := c.Int(logicLimitMaxMemoryKey)
	if err != nil {
		return logic.Limits{}, err
	}
	if memory < 0 {
		return logic.Limits{}, fmt.Errorf("configuration value %q must not be negative", logicLimitMaxMemoryKey)
	}
	return logic.Limits{
		CallTimeout:    time.Duration(timeoutMS) * time.Millisecond,
		MaxSteps:       int64(steps),
		MaxDepth:       depth,
		MaxMemoryBytes: int64(memory),
	}, nil
}

func validateLogicValues(values map[string]any) error {
	candidate := Default()
	candidate.apply(values, "validate")
	_, err := candidate.LogicLimits()
	return err
}
