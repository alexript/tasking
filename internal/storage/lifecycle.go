package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func SoftDeleteEntity(projectRoot string, id domain.ID, now time.Time) error {
	return changeDeletion(projectRoot, id, func(entity *domain.Entity) bool {
		return entity.SoftDelete(now)
	})
}

func RestoreEntity(projectRoot string, id domain.ID, now time.Time) error {
	return changeDeletion(projectRoot, id, func(entity *domain.Entity) bool {
		return entity.Restore(now)
	})
}

func changeDeletion(projectRoot string, id domain.ID, change func(*domain.Entity) bool) error {
	lock, err := LockProject(context.Background(), projectRoot)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	path := EntityPath(projectRoot, id)
	version, err := FileVersion(path)
	if err != nil {
		return err
	}
	entity, err := ReadEntityFile(path)
	if err != nil {
		return err
	}
	if !change(entity) {
		return nil
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		return err
	}
	if _, err := WriteFileAtomic(path, data, &version); err != nil {
		return fmt.Errorf("save deletion marker for %s: %w", id, err)
	}
	return nil
}
