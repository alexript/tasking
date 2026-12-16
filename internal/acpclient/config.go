package acpclient

import (
	"fmt"
	"os"

	"github.com/alexript/tasking/internal/config"
)

type AgentConfig struct {
	Name          string            `json:"name" yaml:"name"`
	Command       string            `json:"command" yaml:"command"`
	Args          []string          `json:"args" yaml:"args"`
	WorkingDir    string            `json:"cwd" yaml:"cwd"`
	Env           map[string]string `json:"env" yaml:"env"`
	AllowRead     bool              `json:"allow_read" yaml:"allow_read"`
	AllowWrite    bool              `json:"allow_write" yaml:"allow_write"`
	AllowTerminal bool              `json:"allow_terminal" yaml:"allow_terminal"`
}

func AgentsFromConfig(cfg *config.Config) (map[string]AgentConfig, error) {
	value, exists := cfg.Value("agents")
	if !exists {
		return map[string]AgentConfig{}, nil
	}
	raw, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("agents configuration must be a map")
	}
	result := map[string]AgentConfig{}
	for name, item := range raw {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("agent %q must be a map", name)
		}
		agent := AgentConfig{Name: name, Args: []string{}, Env: map[string]string{}}
		if command, ok := entry["command"].(string); ok {
			agent.Command = command
		}
		if cwd, ok := entry["cwd"].(string); ok {
			agent.WorkingDir = os.ExpandEnv(cwd)
		}
		agent.AllowRead, _ = entry["allow_read"].(bool)
		agent.AllowWrite, _ = entry["allow_write"].(bool)
		agent.AllowTerminal, _ = entry["allow_terminal"].(bool)
		if args, ok := entry["args"].([]any); ok {
			for _, value := range args {
				text, ok := value.(string)
				if !ok {
					return nil, fmt.Errorf("agent %q args must be strings", name)
				}
				agent.Args = append(agent.Args, text)
			}
		}
		if env, ok := entry["env"].(map[string]any); ok {
			for key, value := range env {
				text, ok := value.(string)
				if !ok {
					return nil, fmt.Errorf("agent %q env %s must be a string", name, key)
				}
				agent.Env[key] = os.ExpandEnv(text)
			}
		}
		if agent.Command == "" {
			return nil, fmt.Errorf("agent %q command is required", name)
		}
		result[name] = agent
	}
	return result, nil
}
