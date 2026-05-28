package handler

import (
	"net/http"
	"strconv"
	"strings"

	"dianzhu/backend/internal/place/model"
	"dianzhu/backend/internal/place/service"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Viewport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	query := service.ValidateViewportQuery(model.ViewportQuery{
		MinLat: readFloat(r, "minLat"),
		MinLng: readFloat(r, "minLng"),
		MaxLat: readFloat(r, "maxLat"),
		MaxLng: readFloat(r, "maxLng"),
		Zoom:   readInt(r, "zoom"),
		PlaceDecisionFilters: model.PlaceDecisionFilters{
			Category: normalizeUpperQuery(r, "category"),
			CityCode: normalizeQuery(r, "cityCode"),
			Intent:   normalizeQuery(r, "intent"),
			Access:   normalizeQuery(r, "access"),
			Trust:    normalizeQuery(r, "trust"),
			Scene:    normalizeQuery(r, "scene"),
			Budget:   normalizeQuery(r, "budget"),
			Audience: normalizeQuery(r, "audience"),
			Sort:     normalizeQuery(r, "sort"),
		},
	})

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"viewport": map[string]any{
			"min_lat": query.MinLat,
			"min_lng": query.MinLng,
			"max_lat": query.MaxLat,
			"max_lng": query.MaxLng,
			"zoom":    query.Zoom,
		},
		"items": h.service.ListViewport(query),
	})
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	query := service.ValidateSearchQuery(model.SearchQuery{
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
		Page:     readInt(r, "page"),
		PageSize: readInt(r, "pageSize"),
		PlaceDecisionFilters: model.PlaceDecisionFilters{
			Category: normalizeUpperQuery(r, "category"),
			CityCode: normalizeQuery(r, "cityCode"),
			Intent:   normalizeQuery(r, "intent"),
			Access:   normalizeQuery(r, "access"),
			Trust:    normalizeQuery(r, "trust"),
			Scene:    normalizeQuery(r, "scene"),
			Budget:   normalizeQuery(r, "budget"),
			Audience: normalizeQuery(r, "audience"),
			Sort:     normalizeQuery(r, "sort"),
		},
	})

	httpx.WriteJSON(w, http.StatusOK, h.service.Search(query))
}

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request, placeID string) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	item, ok := h.service.GetDetail(placeID)
	if !ok {
		httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", service.NotFoundMessage(placeID)))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, item)
}

func readFloat(r *http.Request, key string) float64 {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func readInt(r *http.Request, key string) int {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func normalizeQuery(r *http.Request, key string) string {
	return strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
}

func normalizeUpperQuery(r *http.Request, key string) string {
	return strings.ToUpper(strings.TrimSpace(r.URL.Query().Get(key)))
}
