package handler

import (
	"net/http"

	"dianzhu/backend/internal/profile/dto"
	"dianzhu/backend/internal/profile/service"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		httpx.WriteJSON(w, http.StatusOK, h.service.Summary(httpx.CurrentUserID(r)))
	case http.MethodPatch:
		var request dto.UpdatePreferencesRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, h.service.UpdatePreferences(
			httpx.CurrentUserID(r),
			request.PreferredLanguage,
		))
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}
