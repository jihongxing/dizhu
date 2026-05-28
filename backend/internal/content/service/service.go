package service

import "dianzhu/backend/internal/runtime/state"

type Service struct {
	store *state.Store
}

func New(store *state.Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreateTag(userID int64, placeID string, arrivalToken string, dimension string, tagName string) (state.TagResult, string, bool) {
	return s.store.CreateTag(userID, placeID, arrivalToken, dimension, tagName)
}

func (s *Service) SupportTag(userID int64, placeID string, tagID int64, arrivalToken string) (state.TagResult, string, bool) {
	return s.store.VoteTag(userID, placeID, tagID, arrivalToken, "SUPPORT_TAG")
}

func (s *Service) ObjectTag(userID int64, placeID string, tagID int64, arrivalToken string) (state.TagResult, string, bool) {
	return s.store.VoteTag(userID, placeID, tagID, arrivalToken, "OBJECT_TAG")
}

func (s *Service) CreateGuide(userID int64, placeID string, arrivalToken string, guideText string) (state.GuideResult, string, bool) {
	return s.store.CreateGuide(userID, placeID, arrivalToken, guideText)
}

func (s *Service) ConsensusSummary(userID int64, placeID string) (state.ConsensusSummary, bool) {
	return s.store.ConsensusSummary(userID, placeID)
}

func (s *Service) ChallengeLord(userID int64, placeID string, arrivalToken string) (state.ChallengeResult, string, bool) {
	return s.store.ChallengeLord(userID, placeID, arrivalToken)
}
