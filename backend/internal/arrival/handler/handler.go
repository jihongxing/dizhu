package handler

import (
	"net/http"

	"dianzhu/backend/internal/arrival/dto"
	"dianzhu/backend/internal/arrival/service"
	"dianzhu/backend/internal/runtime/state"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Check(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.ArrivalCheckRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	result, ok := h.service.Check(httpx.CurrentUserID(r), placeID, state.ArrivalInput{
		Latitude:          request.Latitude,
		Longitude:         request.Longitude,
		Accuracy:          request.Accuracy,
		DeviceFingerprint: request.DeviceFingerprint,
		Timestamp:         request.Timestamp,
	})
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("PLACE_NOT_FOUND", "place not found"))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, result)
}
