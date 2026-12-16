package storage

import (
	"context"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func SetEntityDependencies(projectRoot string, id domain.ID, dependencies []domain.ID, now time.Time) error {
	lock, err := LockProject(context.Background(), projectRoot)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	project, err := LoadProject(projectRoot)
	if err != nil {
		return err
	}
	entity := project.Entities[id]
	if entity == nil {
		return domain.ErrEntityNotFound
	}
	if _, err := domain.SetDependencies(project.Entities, id, dependencies, now); err != nil {
		return err
	}
	version := project.Versions[id]
	_, err = WriteEntityAtomic(projectRoot, entity, &version)
	return err
}
