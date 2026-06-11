package service

import "dianzhu/backend/internal/user"

type Service struct {
	store *user.Store
}

func New(store *user.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Summary(userID int64) user.ProfileSummary {
	return s.store.ProfileSummary(userID)
}

func (s *Service) UpdatePreferences(userID int64, preferredLanguage string) user.ProfileSummary {
	return s.store.UpdateUserPreferences(userID, preferredLanguage)
}
