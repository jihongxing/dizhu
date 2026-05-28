package service

import "dianzhu/backend/internal/runtime/state"

type Service struct {
	store *state.Store
}

func New(store *state.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Overview() state.AdminOverview {
	return s.store.AdminOverview()
}

func (s *Service) RiskRecords(limit int) []state.AdminRiskRecord {
	return s.store.AdminRiskRecords(limit)
}

func (s *Service) Activities(limit int) []state.AdminActivityRecord {
	return s.store.AdminRecentActivities(limit)
}

func (s *Service) ReviewRecords(limit int) []state.AdminReviewRecord {
	return s.store.AdminReviewRecords(limit)
}
