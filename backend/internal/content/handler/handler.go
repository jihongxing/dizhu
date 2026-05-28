package handler

import (
	"net/http"
	"strconv"

	"dianzhu/backend/internal/content/dto"
	"dianzhu/backend/internal/content/service"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateTag(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.CreateTagRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	result, code, ok := h.service.CreateTag(
		httpx.CurrentUserID(r),
		placeID,
		request.ArrivalToken,
		request.Dimension,
		request.TagName,
	)
	if !ok {
		httpx.WriteError(w, r, mapCodeToError(code))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) SupportTag(w http.ResponseWriter, r *http.Request, placeID string, tagID int64) {
	h.voteTag(w, r, placeID, tagID, true)
}

func (h *Handler) ObjectTag(w http.ResponseWriter, r *http.Request, placeID string, tagID int64) {
	h.voteTag(w, r, placeID, tagID, false)
}

func (h *Handler) voteTag(w http.ResponseWriter, r *http.Request, placeID string, tagID int64, support bool) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.TagActionRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var (
		result any
		code   string
		ok     bool
	)
	if support {
		result, code, ok = h.service.SupportTag(httpx.CurrentUserID(r), placeID, tagID, request.ArrivalToken)
	} else {
		result, code, ok = h.service.ObjectTag(httpx.CurrentUserID(r), placeID, tagID, request.ArrivalToken)
	}

	if !ok {
		httpx.WriteError(w, r, mapCodeToError(code))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateGuide(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.CreateGuideRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	result, code, ok := h.service.CreateGuide(httpx.CurrentUserID(r), placeID, request.ArrivalToken, request.GuideText)
	if !ok {
		httpx.WriteError(w, r, mapCodeToError(code))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) ConsensusSummary(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	result, ok := h.service.ConsensusSummary(httpx.CurrentUserID(r), placeID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("PLACE_NOT_FOUND", "place not found"))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"place_id":              result.PlaceID,
		"current_lord":          result.CurrentLord,
		"current_lord_id":       result.CurrentLord.UserID,
		"current_lord_nickname": result.CurrentLord.Nickname,
		"current_guide":         result.CurrentGuide,
		"current_guide_id":      result.CurrentGuide.GuideID,
		"current_guide_text":    result.CurrentGuide.GuideText,
		"tags":                  result.Tags,
		"top_tags":              result.Tags,
		"challenge_eligible":    result.ChallengeEligible,
		"can_challenge_lord":    result.ChallengeEligible,
		"user_weight":           result.UserWeight,
		"arrival_context":       result.ArrivalContext,
		"updated_at":            result.UpdatedAt,
	})
}

func (h *Handler) ChallengeLord(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.ChallengeLordRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	result, code, ok := h.service.ChallengeLord(httpx.CurrentUserID(r), placeID, request.ArrivalToken)
	if !ok {
		httpx.WriteError(w, r, mapCodeToError(code))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func ParseTagID(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}

func mapCodeToError(code string) *apperror.Error {
	switch code {
	case "PLACE_NOT_FOUND":
		return apperror.NotFound(code, "place not found")
	case "ARRIVAL_REQUIRED":
		return apperror.Forbidden(code, "arrival verification required")
	case "ARRIVAL_TOKEN_EXPIRED":
		return apperror.Forbidden(code, "arrival token expired")
	case "TAG_DUPLICATED":
		return apperror.New(http.StatusConflict, code, "tag already exists")
	case "FORBIDDEN_ACTION":
		return apperror.Forbidden(code, "forbidden action")
	default:
		return apperror.InvalidArgument("invalid request")
	}
}
