package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

type PickWorkInput = query.PickWorkInput
type WorkReason = query.WorkReason
type BlockedCandidate = query.BlockedCandidate
type PickWorkResult = query.PickWorkResult

func (s *Service) ReadyWork() ([]*domain.Entity, error) {
	mode, err := s.workSelectionMode()
	if err != nil {
		return nil, err
	}
	return query.ReadyWorkWithMode(s.Entities(), mode)
}

func ReadyWork(entities map[domain.ID]*domain.Entity) ([]*domain.Entity, error) {
	return query.ReadyWork(entities)
}

func (s *Service) PickWork(input PickWorkInput) (PickWorkResult, error) {
	mode, err := s.workSelectionMode()
	if err != nil {
		return PickWorkResult{}, err
	}
	if input.SelectionMode == "" {
		input.SelectionMode = mode
	}
	return query.PickWork(s.Entities(), input)
}

func PickWork(entities map[domain.ID]*domain.Entity, input PickWorkInput) (PickWorkResult, error) {
	return query.PickWork(entities, input)
}

func (s *Service) workSelectionMode() (domain.WorkSelectionMode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config.WorkSelectionMode()
}
