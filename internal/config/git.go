package config

import (
	"fmt"
	"sort"
	"strings"
)

const GitAutoCommitEnabledKey = "git.auto_commit.enabled"

type GitSignatureConfig struct {
	Name  string
	Email string
}

type GitAutoCommitConfig struct {
	Enabled   bool
	Author    GitSignatureConfig
	Committer GitSignatureConfig
	Templates map[string]string
}

func (c *Config) GitAutoCommit() (GitAutoCommitConfig, error) {
	enabled, ok := c.Value(GitAutoCommitEnabledKey)
	if !ok {
		return GitAutoCommitConfig{}, fmt.Errorf("configuration value %q is missing", GitAutoCommitEnabledKey)
	}
	enabledValue, ok := enabled.(bool)
	if !ok {
		return GitAutoCommitConfig{}, fmt.Errorf("configuration value %q must be a boolean", GitAutoCommitEnabledKey)
	}
	author, err := c.gitSignature("author")
	if err != nil {
		return GitAutoCommitConfig{}, err
	}
	committer, err := c.gitSignature("committer")
	if err != nil {
		return GitAutoCommitConfig{}, err
	}
	templates, err := c.gitTemplates()
	if err != nil {
		return GitAutoCommitConfig{}, err
	}
	return GitAutoCommitConfig{
		Enabled: enabledValue, Author: author, Committer: committer, Templates: templates,
	}, nil
}

func (c *Config) gitSignature(name string) (GitSignatureConfig, error) {
	prefix := "git.auto_commit." + name
	authorName, err := c.gitString(prefix + ".name")
	if err != nil {
		return GitSignatureConfig{}, err
	}
	email, err := c.gitString(prefix + ".email")
	if err != nil {
		return GitSignatureConfig{}, err
	}
	return GitSignatureConfig{Name: authorName, Email: email}, nil
}

func (c *Config) gitTemplates() (map[string]string, error) {
	const key = "git.auto_commit.templates"
	value, ok := c.Value(key)
	if !ok {
		return nil, fmt.Errorf("configuration value %q is missing", key)
	}
	values, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("configuration value %q must be a map", key)
	}
	templates := make(map[string]string, len(values))
	operations := make([]string, 0, len(values))
	for operation := range values {
		operations = append(operations, operation)
	}
	sort.Strings(operations)
	for _, operation := range operations {
		template, ok := values[operation].(string)
		if !ok || strings.TrimSpace(template) == "" {
			return nil, fmt.Errorf("configuration value %q must be a non-empty string", key+"."+operation)
		}
		if err := ValidateMessageTemplate(operation, template); err != nil {
			return nil, fmt.Errorf("configuration value %q: %w", key+"."+operation, err)
		}
		templates[operation] = template
	}
	return templates, nil
}

func (c *Config) gitString(key string) (string, error) {
	value, ok := c.Value(key)
	if !ok {
		return "", fmt.Errorf("configuration value %q is missing", key)
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("configuration value %q must be a string", key)
	}
	return text, nil
}

func validateGitValues(values map[string]any) error {
	candidate := Default()
	candidate.apply(values, "validate")
	_, err := candidate.GitAutoCommit()
	return err
}

func ShouldAutoCommitConfigSave(before *Config, scope Scope) bool {
	return scope == ScopeProject && before != nil && before.Bool(GitAutoCommitEnabledKey)
}
