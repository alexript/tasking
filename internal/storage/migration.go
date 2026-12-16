package storage

import (
	"fmt"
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

func (m *Migrator) Migrate(data []byte, from, to int) ([]byte, error) {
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
