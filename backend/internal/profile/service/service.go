package service

import "dianzhu/backend/internal/runtime/state"

type Service struct {
	store *state.Store
}

func New(store *state.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Summary(userID int64) state.ProfileSummary {
	return s.store.ProfileSummary(userID)
}

func (s *Service) UpdatePreferences(userID int64, preferredLanguage string) state.ProfileSummary {
	return s.store.UpdateUserPreferences(userID, preferredLanguage)
}

func (s *Service) Arrivals(userID int64) []state.ProfileArrivalItem {
	return s.store.ProfileArrivals(userID)
}

func (s *Service) Lords(userID int64) []state.ProfileLordItem {
	return s.store.ProfileLords(userID)
}

func (s *Service) SavedPlaces(userID int64) []state.SavedPlaceItem {
	return s.store.SavedPlaces(userID)
}

func (s *Service) IsPlaceSaved(userID int64, placeValue string) (state.SavedPlaceState, bool) {
	return s.store.IsPlaceSaved(userID, placeValue)
}

func (s *Service) SavePlace(userID int64, placeValue string) (state.SavedPlaceState, bool) {
	return s.store.SavePlace(userID, placeValue)
}

func (s *Service) UnsavePlace(userID int64, placeValue string) (state.SavedPlaceState, bool) {
	return s.store.UnsavePlace(userID, placeValue)
}
