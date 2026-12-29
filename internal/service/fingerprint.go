package service

import (
	"encoding/binary"
	"sort"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

// FNV-1a constants for the tree fingerprint hash.
const (
	fnvOffset64 uint64 = 14695981039346656037
	fnvPrime64  uint64 = 1099511628211
)

// hashFingerprintString mixes a string into the running FNV-1a hash with a
// separator byte so field boundaries cannot merge.
func hashFingerprintString(hash *uint64, value string) {
	for index := 0; index < len(value); index++ {
		*hash ^= uint64(value[index])
		*hash *= fnvPrime64
	}
	*hash ^= 0
	*hash *= fnvPrime64
}

func hashFingerprintInt(hash *uint64, value int64) {
	hashFingerprintString(hash, string(binary.LittleEndian.AppendUint64(nil, uint64(value))))
}

func hashFingerprintTime(hash *uint64, value *time.Time) {
	if value == nil {
		hashFingerprintString(hash, "-")
		return
	}
	hashFingerprintInt(hash, value.UnixNano())
}

// TreeFingerprint returns a cheap hash of the entity data that shapes the
// project tree: hierarchy, child order, titles, kinds, priorities, lifecycle
// timestamps and dependencies. Fields that never alter the tree (descriptions,
// results, related links) are excluded, so the TUI can skip tree rebuilds
// whenever the fingerprint is unchanged.
func (s *Service) TreeFingerprint() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entities := s.project.Entities
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	hash := fnvOffset64
	for _, id := range ids {
		entity := entities[id]
		hashFingerprintString(&hash, string(entity.ID))
		hashFingerprintString(&hash, string(entity.ParentID))
		hashFingerprintString(&hash, string(entity.Kind))
		hashFingerprintString(&hash, entity.Title)
		hashFingerprintInt(&hash, entity.Priority)
		hashFingerprintTime(&hash, entity.CompletedAt)
		hashFingerprintTime(&hash, entity.ReopenedAt)
		hashFingerprintTime(&hash, entity.DeletedAt)
		for _, dependency := range entity.DependsOn {
			hashFingerprintString(&hash, string(dependency))
		}
	}
	return hash
}
