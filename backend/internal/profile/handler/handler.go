package handler

import (
	"net/http"
	"strings"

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

func (h *Handler) Arrivals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.Arrivals(httpx.CurrentUserID(r)),
	})
}

func (h *Handler) Lords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.Lords(httpx.CurrentUserID(r)),
	})
}

func (h *Handler) SavedPlaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.SavedPlaces(httpx.CurrentUserID(r)),
	})
}

func (h *Handler) SavedPlace(w http.ResponseWriter, r *http.Request) {
	placeID := strings.TrimPrefix(r.URL.Path, "/api/v1/profile/me/saved-places/")
	placeID = strings.TrimSpace(placeID)
	if placeID == "" || strings.Contains(placeID, "/") {
		httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
		return
	}

	userID := httpx.CurrentUserID(r)
	switch r.Method {
	case http.MethodGet:
		state, ok := h.service.IsPlaceSaved(userID, placeID)
		if !ok {
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, state)
	case http.MethodPut:
		state, ok := h.service.SavePlace(userID, placeID)
		if !ok {
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, state)
	case http.MethodDelete:
		state, ok := h.service.UnsavePlace(userID, placeID)
		if !ok {
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, state)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}
