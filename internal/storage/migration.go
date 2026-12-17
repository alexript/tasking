package storage

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Migration interface {
	FromVersion() int
	Migrate([]byte) ([]byte, error)
}

type MigrationFunc struct {
	From int
	Func func([]byte) ([]byte, error)
}

func (m MigrationFunc) FromVersion() int { return m.From }
func (m MigrationFunc) Migrate(data []byte) ([]byte, error) {
	return m.Func(data)
}

type Migrator struct {
	migrations map[int]Migration
}

func NewMigrator() *Migrator {
	return &Migrator{migrations: map[int]Migration{}}
}

func (m *Migrator) Register(migration Migration) error {
	if migration.FromVersion() < 1 {
		return fmt.Errorf("invalid migration version %d", migration.FromVersion())
	}
	if _, exists := m.migrations[migration.FromVersion()]; exists {
		return fmt.Errorf("migration from version %d is already registered", migration.FromVersion())
	}
	m.migrations[migration.FromVersion()] = migration
	return nil
}

func MigrateFileAtomic(path string, to int, migrator *Migrator) error {
	if migrator == nil {
		return fmt.Errorf("migrator is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	version, err := FileVersion(path)
	if err != nil {
		return err
	}
	from, err := entitySchema(data)
	if err != nil {
		return err
	}
	migrated, err := migrator.Migrate(data, from, to)
	if err != nil {
		return err
	}
	if _, err := parseEntity(migrated, to); err != nil {
		return fmt.Errorf("validate migrated entity: %w", err)
	}
	_, err = WriteFileAtomic(path, migrated, &version)
	return err
}

func entitySchema(data []byte) (int, error) {
	normalized := normalizeNewlines(string(data))
	if !strings.HasPrefix(normalized, "---\n") {
		return 0, fmt.Errorf("entity front matter is missing")
	}
	remainder := strings.TrimPrefix(normalized, "---\n")
	end := strings.Index(remainder, "\n---")
	if end < 0 {
		return 0, fmt.Errorf("entity front matter is not terminated")
	}
	var metadata struct {
		Schema int `yaml:"schema"`
	}
	if err := yaml.Unmarshal([]byte(remainder[:end]), &metadata); err != nil {
		return 0, err
	}
	if metadata.Schema < 1 {
		return 0, fmt.Errorf("invalid entity schema %d", metadata.Schema)
	}
	return metadata.Schema, nil
}

func (m *Migrator) Migrate(data []byte, from, to int) ([]byte, error) {
	if m == nil {
		return nil, fmt.Errorf("migrator is required")
	}
	if from > to {
		return nil, fmt.Errorf("entity schema downgrade from %d to %d is not supported", from, to)
	}
	for from < to {
		migration := m.migrations[from]
		if migration == nil {
			return nil, fmt.Errorf("migration from version %d is not registered", from)
		}
		var err error
		data, err = migration.Migrate(data)
		if err != nil {
			return nil, fmt.Errorf("migrate version %d: %w", from, err)
		}
		from++
	}
	return data, nil
}
