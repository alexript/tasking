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
	return query.ReadyWork(s.Entities())
}

func ReadyWork(entities map[domain.ID]*domain.Entity) ([]*domain.Entity, error) {
	return query.ReadyWork(entities)
}

func (s *Service) PickWork(input PickWorkInput) (PickWorkResult, error) {
	return query.PickWork(s.Entities(), input)
}

func PickWork(entities map[domain.ID]*domain.Entity, input PickWorkInput) (PickWorkResult, error) {
	return query.PickWork(entities, input)
}
