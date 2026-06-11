package handler

import (
	"net/http"
	"strconv"
	"strings"

	"dianzhu/backend/internal/localfood/dto"
	"dianzhu/backend/internal/localfood/service"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/httpx"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Regions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, h.service.ListRegions())
}

func (h *Handler) RegionDetail(w http.ResponseWriter, r *http.Request, regionID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	item, ok := h.service.GetRegion(regionID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("REGION_NOT_FOUND", "region not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) RegionFoods(w http.ResponseWriter, r *http.Request, regionID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	response, ok := h.service.ListFoodsByRegion(regionID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("REGION_NOT_FOUND", "region not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) FoodDetail(w http.ResponseWriter, r *http.Request, foodID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	response, ok := h.service.GetFoodDetail(foodID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("FOOD_NOT_FOUND", "food item not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) FoodShops(w http.ResponseWriter, r *http.Request, foodID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	response, ok := h.service.ListShopsByFood(foodID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("FOOD_NOT_FOUND", "food item not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) ShopDetail(w http.ResponseWriter, r *http.Request, shopID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	response, ok := h.service.GetShopDetail(shopID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("SHOP_NOT_FOUND", "shop not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) ShopEvidence(w http.ResponseWriter, r *http.Request, shopID int64) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	response, ok := h.service.ListEvidenceByShop(shopID)
	if !ok {
		httpx.WriteError(w, r, apperror.NotFound("SHOP_NOT_FOUND", "shop not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) RecentEvidence(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		httpx.WriteJSON(w, http.StatusOK, h.service.ListRecentEvidence(readInt(r, "limit")))
	case http.MethodPost:
		var request dto.CreateEvidenceRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		response, err := h.service.CreateEvidence(request)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}
}

func (h *Handler) Discover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, h.service.ListDiscoveryLeads(
		readInt64(r, "region_id"),
		r.URL.Query().Get("type"),
		readInt(r, "limit"),
	))
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, h.service.Search(r.URL.Query().Get("q")))
}

func (h *Handler) CreateSupplyStatusLog(w http.ResponseWriter, r *http.Request, foodShopID int64) {
	if r.Method != http.MethodPost {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodPost))
		return
	}

	var request dto.CreateSupplyStatusLogRequest
	if err := httpx.ReadJSON(r, &request); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	response, err := h.service.CreateSupplyStatusLog(foodShopID, request)
	if err != nil {
		httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) SavedItems(w http.ResponseWriter, r *http.Request) {
	userID := httpx.CurrentUserID(r)
	switch r.Method {
	case http.MethodGet:
		httpx.WriteJSON(w, http.StatusOK, h.service.ListSavedItems(userID))
	case http.MethodPost:
		var request dto.SaveItemRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		response, err := h.service.SaveItem(userID, request)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}

func (h *Handler) SavedItem(w http.ResponseWriter, r *http.Request, targetType string, targetID int64) {
	userID := httpx.CurrentUserID(r)
	switch r.Method {
	case http.MethodGet:
		response, err := h.service.IsSavedItem(userID, targetType, targetID)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response)
	case http.MethodDelete:
		response, err := h.service.UnsaveItem(userID, targetType, targetID)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}

func (h *Handler) Subscriptions(w http.ResponseWriter, r *http.Request) {
	userID := httpx.CurrentUserID(r)
	switch r.Method {
	case http.MethodGet:
		httpx.WriteJSON(w, http.StatusOK, h.service.ListSubscriptions(userID))
	case http.MethodPost:
		var request dto.CreateSubscriptionRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		response, err := h.service.CreateSubscription(userID, request)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}

func (h *Handler) ShopCertifications(w http.ResponseWriter, r *http.Request, shopID int64) {
	switch r.Method {
	case http.MethodGet:
		item, ok := h.service.GetShopCertification(shopID)
		if !ok {
			httpx.WriteError(w, r, apperror.NotFound("CERTIFICATION_NOT_FOUND", "certification not found"))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, item)
	case http.MethodPost:
		var request dto.CreateShopCertificationRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		response, err := h.service.CreateShopCertification(shopID, request)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}

func (h *Handler) ShopUpdates(w http.ResponseWriter, r *http.Request, shopID int64) {
	switch r.Method {
	case http.MethodGet:
		response, ok := h.service.ListShopUpdates(shopID)
		if !ok {
			httpx.WriteError(w, r, apperror.NotFound("SHOP_NOT_FOUND", "shop not found"))
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response)
	case http.MethodPost:
		var request dto.CreateShopUpdateRequest
		if err := httpx.ReadJSON(r, &request); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		response, err := h.service.CreateShopUpdate(shopID, request)
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument(err.Error()))
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, response)
	default:
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
	}
}

func (h *Handler) Subscription(w http.ResponseWriter, r *http.Request, subscriptionID int64) {
	if r.Method != http.MethodDelete {
		httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodDelete))
		return
	}
	if !h.service.DeleteSubscription(httpx.CurrentUserID(r), subscriptionID) {
		httpx.WriteError(w, r, apperror.NotFound("SUBSCRIPTION_NOT_FOUND", "subscription not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"subscription_id": subscriptionID,
		"deleted":         true,
	})
}

func ParseID(value string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(value), 10, 64)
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

func readInt64(r *http.Request, key string) int64 {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}
