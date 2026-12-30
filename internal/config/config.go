package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/storage"
	"gopkg.in/yaml.v3"
)

type Scope string

const (
	ScopeUser    Scope = "user"
	ScopeProject Scope = "project"
)

type LoadOptions struct {
	ProjectRoot string
	CLI         map[string]any
	Session     map[string]any
}

type Config struct {
	Values  map[string]any
	Sources map[string]string
}

func DefaultValues() map[string]any {
	return map[string]any{
		"schema_version": 1,
		"locale":         l10n.SystemLocale(),
		"theme":          "default",
		"nerdfont":       "auto",
		"scrollbars":     true,
		"default_priority": map[string]any{
			"epic": 20, "story": 20, "task": 20, "subtask": 20, "bug": 20,
		},
		"search": map[string]any{
			"group": "none",
			"sort":  "relevance",
			"limit": 100,
		},
		"work":   map[string]any{"selection_mode": "default"},
		"keys":   map[string]any{},
		"agents": map[string]any{},
		"lock": map[string]any{
			"project_wait_seconds": 5,
		},
		"logic": map[string]any{
			"limits": map[string]any{
				"call_timeout_ms":  2000,
				"max_steps":        1000000,
				"max_depth":        500,
				"max_memory_bytes": 67108864,
			},
		},
		"git": map[string]any{
			"auto_commit": map[string]any{
				"enabled":   true,
				"author":    map[string]any{"name": "", "email": ""},
				"committer": map[string]any{"name": "", "email": ""},
				"templates": map[string]any{},
			},
		},
	}
}

func Default() *Config {
	config := &Config{Values: map[string]any{}, Sources: map[string]string{}}
	config.apply(DefaultValues(), "default")
	return config
}

func Load(options LoadOptions) (*Config, error) {
	config := &Config{Values: map[string]any{}, Sources: map[string]string{}}
	config.apply(DefaultValues(), "default")

	directories := systemConfigDirectories()
	for i := len(directories) - 1; i >= 0; i-- {
		if err := config.applyFile(filepath.Join(directories[i], "tasking", storage.ConfigFileName), "system"); err != nil {
			return nil, err
		}
	}
	if err := config.applyFile(filepath.Join(userConfigDirectory(), "tasking", storage.ConfigFileName), "user"); err != nil {
		return nil, err
	}
	if options.ProjectRoot != "" {
		path := filepath.Join(options.ProjectRoot, storage.ProjectDirName, storage.ConfigFileName)
		if err := config.applyFileChecked(path, "project", true); err != nil {
			return nil, err
		}
	}
	config.apply(options.CLI, "cli")
	config.apply(options.Session, "session")
	if err := config.ApplyLocale(); err != nil {
		return nil, err
	}
	if _, err := config.GitAutoCommit(); err != nil {
		return nil, err
	}
	if _, err := config.ProjectLockWait(); err != nil {
		return nil, err
	}
	if _, err := config.WorkSelectionMode(); err != nil {
		return nil, err
	}
	if _, err := config.LogicLimits(); err != nil {
		return nil, err
	}
	return config, nil
}

func LoadIsolated(base *Config, projectRoot string, session map[string]any) (*Config, error) {
	return LoadIsolatedWithOverrides(base, nil, projectRoot, session)
}

func LoadIsolatedWithOverrides(base *Config, user map[string]any, projectRoot string, session map[string]any) (*Config, error) {
	if base == nil {
		base = Default()
	}
	config := &Config{Values: map[string]any{}, Sources: map[string]string{}}
	config.apply(base.Values, "base")
	config.apply(user, "user")
	if projectRoot != "" {
		path := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
		if err := config.applyFileChecked(path, "project", true); err != nil {
			return nil, err
		}
	}
	config.apply(session, "session")
	if err := config.ApplyLocale(); err != nil {
		return nil, err
	}
	if _, err := config.GitAutoCommit(); err != nil {
		return nil, err
	}
	if _, err := config.ProjectLockWait(); err != nil {
		return nil, err
	}
	if _, err := config.WorkSelectionMode(); err != nil {
		return nil, err
	}
	if _, err := config.LogicLimits(); err != nil {
		return nil, err
	}
	return config, nil
}

func (c *Config) ApplyLocale() error {
	name := c.String("locale")
	normalized, ok := l10n.Normalize(name)
	if !ok {
		return errors.New(l10n.Tr("error.unsupported_locale", name))
	}
	c.Values["locale"] = normalized
	return l10n.SetLocale(normalized)
}

func Save(scope Scope, projectRoot string, patch map[string]any) (string, error) {
	path, _, err := SaveResource(scope, projectRoot, patch)
	return path, err
}

func SaveResource(scope Scope, projectRoot string, patch map[string]any) (string, storage.ChangeSet, error) {
	var path string
	switch scope {
	case ScopeUser:
		path = filepath.Join(userConfigDirectory(), "tasking", storage.ConfigFileName)
	case ScopeProject:
		if projectRoot == "" {
			return "", storage.ChangeSet{}, l10n.Message("error.project_root_required")
		}
		path = filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	default:
		return "", storage.ChangeSet{}, fmt.Errorf("%s", l10n.Tr("error.unknown_scope", scope))
	}
	if scope == ScopeUser {
		if err := guardUserConfigWriteInTests(path); err != nil {
			return "", storage.ChangeSet{}, err
		}
	}

	values, err := readFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", storage.ChangeSet{}, err
	}
	merge(values, patch)
	if scope == ScopeProject {
		if _, exists := values["schema_version"]; !exists {
			values["schema_version"] = 1
		}
		if err := validateProjectValues(values, ""); err != nil {
			return "", storage.ChangeSet{}, err
		}
	}
	if err := validateGitValues(values); err != nil {
		return "", storage.ChangeSet{}, err
	}
	if err := validateLockValues(values); err != nil {
		return "", storage.ChangeSet{}, err
	}
	if err := validateLogicValues(values); err != nil {
		return "", storage.ChangeSet{}, err
	}
	candidate := Default()
	candidate.apply(values, "")
	if _, err := candidate.WorkSelectionMode(); err != nil {
		return "", storage.ChangeSet{}, err
	}
	data, err := yaml.Marshal(values)
	if err != nil {
		return "", storage.ChangeSet{}, fmt.Errorf("%s: %w", l10n.Tr("error.config_encode", path), err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", storage.ChangeSet{}, err
	}
	if scope == ScopeUser {
		if _, err := storage.WriteFileAtomic(path, data, nil); err != nil {
			return "", storage.ChangeSet{}, fmt.Errorf("%s: %w", l10n.Tr("error.config_write", path), err)
		}
		return path, storage.ChangeSet{}, nil
	}
	resource, _, err := storage.WriteResourceAtomic(projectRoot, path, data, nil)
	if err != nil {
		return "", storage.ChangeSet{}, fmt.Errorf("%s: %w", l10n.Tr("error.config_write", path), err)
	}
	changes := storage.ChangeSet{Operation: "config", Resources: configurationKeys(patch, "")}
	if resource.Path != "" {
		if err := changes.Add(resource); err != nil {
			return "", storage.ChangeSet{}, err
		}
	}
	return path, changes, nil
}

func ResetProjectOverride(projectRoot, key string) error {
	_, err := ResetProjectOverrideResource(projectRoot, key)
	return err
}

func ResetProjectOverrideResource(projectRoot, key string) (storage.ChangeSet, error) {
	path := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	values, err := readFile(path)
	if err != nil {
		return storage.ChangeSet{}, err
	}
	parts := strings.Split(key, ".")
	deleteNested(values, parts)
	data, err := yaml.Marshal(values)
	if err != nil {
		return storage.ChangeSet{}, err
	}
	resource, _, err := storage.WriteResourceAtomic(projectRoot, path, data, nil)
	if err != nil {
		return storage.ChangeSet{}, err
	}
	changes := storage.ChangeSet{Operation: "config", Resources: []string{key}}
	if resource.Path != "" {
		if err := changes.Add(resource); err != nil {
			return storage.ChangeSet{}, err
		}
	}
	return changes, nil
}

func (c *Config) Value(key string) (any, bool) {
	parts := strings.Split(key, ".")
	var current any = c.Values
	for _, part := range parts {
		values, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = values[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func (c *Config) String(key string) string {
	value, _ := c.Value(key)
	text, _ := value.(string)
	return text
}

func (c *Config) Bool(key string) bool {
	value, _ := c.Value(key)
	result, _ := value.(bool)
	return result
}

func (c *Config) WorkSelectionMode() (domain.WorkSelectionMode, error) {
	mode := domain.WorkSelectionMode(c.String("work.selection_mode"))
	if !mode.Valid() {
		return "", fmt.Errorf("unknown work.selection_mode %q", mode)
	}
	return mode, nil
}

func (c *Config) Int(key string) (int, error) {
	value, exists := c.Value(key)
	if !exists {
		return 0, fmt.Errorf("%s", l10n.Tr("error.config_missing", key))
	}
	switch number := value.(type) {
	case int:
		return number, nil
	case int64:
		return int(number), nil
	case float64:
		if number != float64(int(number)) {
			return 0, fmt.Errorf("%s", l10n.Tr("error.config_integer", key))
		}
		return int(number), nil
	case string:
		result, err := strconv.Atoi(number)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", l10n.Tr("error.config_integer", key), err)
		}
		return result, nil
	default:
		return 0, fmt.Errorf("%s", l10n.Tr("error.config_integer", key))
	}
}

func (c *Config) Source(key string) string {
	return c.Sources[key]
}

func (c *Config) applyFile(path, source string) error {
	return c.applyFileChecked(path, source, false)
}

func (c *Config) applyFileChecked(path, source string, project bool) error {
	values, err := readFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if project {
		if err := validateProjectValues(values, ""); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	c.apply(values, source)
	return nil
}

func (c *Config) apply(patch map[string]any, source string) {
	mergeWithSource(c.Values, c.Sources, patch, source, "")
}

func readFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}, err
	}
	values := map[string]any{}
	if err := yaml.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("error.config_decode", path), err)
	}
	return values, nil
}

// merge applies a patch with deletion semantics: a nil patch value removes
// the key from the destination (recursively for nested maps). Maps newly
// created by the patch are dropped again when they end up empty.
func merge(destination, patch map[string]any) {
	for key, value := range patch {
		if value == nil {
			delete(destination, key)
			continue
		}
		patchMap, patchIsMap := value.(map[string]any)
		destinationMap, destinationIsMap := destination[key].(map[string]any)
		if patchIsMap && destinationIsMap {
			merge(destinationMap, patchMap)
			continue
		}
		if patchIsMap {
			destinationMap = map[string]any{}
			destination[key] = destinationMap
			merge(destinationMap, patchMap)
			if len(destinationMap) == 0 {
				delete(destination, key)
			}
			continue
		}
		destination[key] = value
	}
}

func mergeWithSource(destination map[string]any, sources map[string]string, patch map[string]any, source, prefix string) {
	for key, value := range patch {
		if value == nil {
			continue
		}
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		patchMap, patchIsMap := value.(map[string]any)
		destinationMap, destinationIsMap := destination[key].(map[string]any)
		if patchIsMap && destinationIsMap {
			mergeWithSource(destinationMap, sources, patchMap, source, path)
			continue
		}
		if patchIsMap {
			destinationMap = map[string]any{}
			destination[key] = destinationMap
			mergeWithSource(destinationMap, sources, patchMap, source, path)
			if len(patchMap) == 0 && sources != nil {
				sources[path] = source
			}
			continue
		}
		destination[key] = value
		if sources != nil {
			sources[path] = source
		}
	}
}

func configurationKeys(values map[string]any, prefix string) []string {
	keys := []string{}
	for key, value := range values {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if child, ok := value.(map[string]any); ok && len(child) > 0 {
			keys = append(keys, configurationKeys(child, path)...)
		} else {
			keys = append(keys, path)
		}
	}
	sort.Strings(keys)
	return keys
}

func deleteNested(values map[string]any, parts []string) bool {
	if len(parts) == 1 {
		delete(values, parts[0])
		return len(values) == 0
	}
	child, ok := values[parts[0]].(map[string]any)
	if !ok {
		return false
	}
	if deleteNested(child, parts[1:]) {
		delete(values, parts[0])
	}
	return len(values) == 0
}

var environmentReference = regexp.MustCompile(`^\$(?:[A-Za-z_][A-Za-z0-9_]*|\{[A-Za-z_][A-Za-z0-9_]*\})$`)

func validateProjectValues(values map[string]any, prefix string) error {
	if prefix == "" {
		version, exists := values["schema_version"]
		if !exists {
			return l10n.Message("error.schema_required")
		}
		versionNumber, ok := version.(int)
		if !ok || versionNumber != 1 {
			return fmt.Errorf("%s", l10n.Tr("error.schema_unsupported", version))
		}
	}
	for key, value := range values {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		normalized := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
		if err := validateProjectValue(value, path, normalized); err != nil {
			return err
		}
	}
	return nil
}

func ValidateProjectValues(values map[string]any) error {
	return validateProjectValues(values, "")
}

func validateProjectValue(value any, path, normalizedKey string) error {
	if child, ok := value.(map[string]any); ok {
		return validateProjectValues(child, path)
	}
	if items, ok := value.([]any); ok {
		for index, item := range items {
			if err := validateProjectValue(item, fmt.Sprintf("%s[%d]", path, index), normalizedKey); err != nil {
				return err
			}
		}
		return nil
	}
	text, isString := value.(string)
	if isString && environmentReference.MatchString(text) {
		return nil
	}
	if isSecretKey(normalizedKey) || (isString && isSecretValue(text)) {
		return fmt.Errorf("%s", l10n.Tr("error.project_secret", path))
	}
	return nil
}

func isSecretValue(value string) bool {
	for _, prefix := range []string{"ghp_", "github_pat_", "gho_", "ghu_", "ghs_", "ghr_", "sk-", "xoxb-", "xoxp-", "xoxa-", "xoxr-", "xoxs-"} {
		if strings.HasPrefix(value, prefix) {
			return true
		}
	}
	return false
}

func isSecretKey(key string) bool {
	for _, fragment := range []string{"secret", "token", "password", "api_key", "credential"} {
		if strings.Contains(key, fragment) {
			return true
		}
	}
	return false
}

func systemConfigDirectories() []string {
	value := os.Getenv("XDG_CONFIG_DIRS")
	if value == "" {
		return defaultSystemConfigDirectories(runtime.GOOS)
	}
	parts := filepath.SplitList(value)
	result := parts[:0]
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func defaultSystemConfigDirectories(goos string) []string {
	if goos == "windows" {
		if programData := os.Getenv("ProgramData"); programData != "" {
			return []string{programData}
		}
		return []string{`C:\ProgramData`}
	}
	return []string{"/etc/xdg"}
}

func userConfigDirectory() string {
	if value := os.Getenv("XDG_CONFIG_HOME"); value != "" {
		return value
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config"
	}
	return filepath.Join(home, ".config")
}
