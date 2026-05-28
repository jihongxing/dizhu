package service

import "dianzhu/backend/internal/runtime/state"

type Service struct {
	store *state.Store
}

func New(store *state.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Check(userID int64, placeID string, input state.ArrivalInput) (state.ArrivalResult, bool) {
	return s.store.CheckArrival(userID, placeID, input)
}
