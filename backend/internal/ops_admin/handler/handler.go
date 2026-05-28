package handler

import (
	"net/http"
	"strconv"
	"strings"

	opsservice "dianzhu/backend/internal/ops_admin/service"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *opsservice.Service
}

func New(service *opsservice.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, h.service.Overview())
}

func (h *Handler) RiskRecords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.RiskRecords(readLimit(r, 20)),
	})
}

func (h *Handler) Activities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.Activities(readLimit(r, 20)),
	})
}

func (h *Handler) ReviewRecords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"items": h.service.ReviewRecords(readLimit(r, 20)),
	})
}

func readLimit(r *http.Request, fallback int) int {
	value := strings.TrimSpace(r.URL.Query().Get("limit"))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	if parsed > 100 {
		return 100
	}
	return parsed
}
