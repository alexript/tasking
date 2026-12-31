package state

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Session struct {
	Selected             string             `yaml:"selected"`
	Expanded             []string           `yaml:"expanded,omitempty"`
	Collapsed            []string           `yaml:"collapsed,omitempty"`
	TreeProportion       int                `yaml:"tree_proportion"`
	DetailProportion     int                `yaml:"detail_proportion"`
	DependencyProportion int                `yaml:"dependency_proportion"`
	LogicBuffers         []LogicBufferState `yaml:"logic_buffers,omitempty"`
	ActiveLogicBuffer    string             `yaml:"active_logic_buffer,omitempty"`
}

type LogicBufferState struct {
	Layer        string `yaml:"layer"`
	Name         string `yaml:"name"`
	Content      string `yaml:"content"`
	SavedContent string `yaml:"saved_content"`
	Dirty        bool   `yaml:"dirty,omitempty"`
	ScrollRow    int    `yaml:"scroll_row,omitempty"`
	CursorLine   int    `yaml:"cursor_line,omitempty"`
	CursorColumn int    `yaml:"cursor_column,omitempty"`
}

func DefaultSession() Session {
	return Session{Expanded: []string{}, Collapsed: []string{}, TreeProportion: 1, DetailProportion: 2, DependencyProportion: 1}
}

func Load(projectRoot string) (Session, error) {
	data, err := os.ReadFile(Path(projectRoot))
	if errors.Is(err, os.ErrNotExist) {
		return DefaultSession(), nil
	}
	if err != nil {
		return Session{}, err
	}
	session := DefaultSession()
	if err := yaml.Unmarshal(data, &session); err != nil {
		return Session{}, err
	}
	if session.TreeProportion <= 0 {
		session.TreeProportion = 1
	}
	if session.DetailProportion <= 0 {
		session.DetailProportion = 2
	}
	if session.DependencyProportion <= 0 {
		session.DependencyProportion = 1
	}
	return session, nil
}

func Save(projectRoot string, session Session) error {
	path := Path(projectRoot)
	data, err := yaml.Marshal(session)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".session-*.tmp")
	if err != nil {
		return err
	}
	name := temporary.Name()
	defer os.Remove(name)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func Path(projectRoot string) string {
	return ProjectDirectory(projectRoot) + ".yaml"
}

func ProjectDirectory(projectRoot string) string {
	digest := sha256.Sum256([]byte(projectRoot))
	return filepath.Join(stateDirectory(), "tasking", "projects", hex.EncodeToString(digest[:]))
}

func UXRunsDirectory(projectRoot string) string {
	return filepath.Join(ProjectDirectory(projectRoot), "ux", "runs")
}

func stateDirectory() string {
	if value := os.Getenv("XDG_STATE_HOME"); value != "" {
		return value
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".state"
	}
	return filepath.Join(home, ".local", "state")
}
