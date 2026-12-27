package service

import "github.com/alexript/tasking/internal/logic"

func (s *Service) LogicReference() logic.Reference {
	return logic.HostReference()
}
