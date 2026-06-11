package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	localfoodhandler "dianzhu/backend/internal/localfood/handler"
	profilehandler "dianzhu/backend/internal/profile/handler"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
	"dianzhu/backend/internal/shared/httpx"
	"dianzhu/backend/internal/shared/middleware"
)

type Dependencies struct {
	Config           config.Config
	Logger           *slog.Logger
	PostgresStatus   deps.Status
	RedisStatus      deps.Status
	LocalFoodHandler *localfoodhandler.Handler
	ProfileHandler   *profilehandler.Handler
}

func NewRouter(appDeps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"status":      "ok",
			"service":     appDeps.Config.Name,
			"version":     appDeps.Config.Version,
			"environment": appDeps.Config.Env,
			"time":        time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
			return
		}

		statusCode := http.StatusOK
		overall := "ready"

		if (appDeps.PostgresStatus.Enabled && appDeps.PostgresStatus.State != deps.StateReady) ||
			(appDeps.RedisStatus.Enabled && appDeps.RedisStatus.State != deps.StateReady) {
			statusCode = http.StatusServiceUnavailable
			overall = "degraded"
		}

		httpx.WriteJSON(w, statusCode, map[string]any{
			"status": overall,
			"dependencies": map[string]deps.Status{
				"postgres": appDeps.PostgresStatus,
				"redis":    appDeps.RedisStatus,
			},
			"time": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/api/v1/system/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteError(w, r, apperror.MethodNotAllowed(http.MethodGet))
			return
		}
		if !appDeps.Config.ExposeSystemInfo {
			httpx.WriteError(w, r, apperror.NotFound("SYSTEM_INFO_NOT_FOUND", "system info not found"))
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"name":            appDeps.Config.Name,
			"version":         appDeps.Config.Version,
			"env":             appDeps.Config.Env,
			"port":            appDeps.Config.Port,
			"log_level":       appDeps.Config.LogLevel,
			"allowed_origins": appDeps.Config.AllowedOrigins,
			"time_format":     time.RFC3339,
			"pagination": map[string]string{
				"page":      "1-based integer",
				"page_size": "positive integer",
			},
		})
	})

	mux.HandleFunc("/api/v1/search", appDeps.LocalFoodHandler.Search)
	mux.HandleFunc("/api/v1/regions", appDeps.LocalFoodHandler.Regions)
	mux.HandleFunc("/api/v1/discover", appDeps.LocalFoodHandler.Discover)
	mux.HandleFunc("/api/v1/evidence", appDeps.LocalFoodHandler.RecentEvidence)
	mux.HandleFunc("/api/v1/profile/me", appDeps.ProfileHandler.Summary)
	mux.HandleFunc("/api/v1/profile/me/saved-items", appDeps.LocalFoodHandler.SavedItems)
	mux.HandleFunc("/api/v1/profile/me/subscriptions", appDeps.LocalFoodHandler.Subscriptions)
	mux.HandleFunc("/api/v1/profile/me/saved-items/", func(w http.ResponseWriter, r *http.Request) {
		savedPath := strings.TrimPrefix(r.URL.Path, "/api/v1/profile/me/saved-items/")
		parts := strings.Split(strings.Trim(savedPath, "/"), "/")
		if len(parts) != 2 {
			httpx.WriteError(w, r, apperror.NotFound("SAVED_ITEM_NOT_FOUND", "saved item not found"))
			return
		}
		targetID, err := localfoodhandler.ParseID(parts[1])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid saved item target id"))
			return
		}
		appDeps.LocalFoodHandler.SavedItem(w, r, parts[0], targetID)
	})
	mux.HandleFunc("/api/v1/profile/me/subscriptions/", func(w http.ResponseWriter, r *http.Request) {
		subscriptionPath := strings.TrimPrefix(r.URL.Path, "/api/v1/profile/me/subscriptions/")
		parts := strings.Split(strings.Trim(subscriptionPath, "/"), "/")
		if len(parts) != 1 || strings.TrimSpace(parts[0]) == "" {
			httpx.WriteError(w, r, apperror.NotFound("SUBSCRIPTION_NOT_FOUND", "subscription not found"))
			return
		}
		subscriptionID, err := localfoodhandler.ParseID(parts[0])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid subscription id"))
			return
		}
		appDeps.LocalFoodHandler.Subscription(w, r, subscriptionID)
	})
	mux.HandleFunc("/api/v1/regions/", func(w http.ResponseWriter, r *http.Request) {
		regionPath := strings.TrimPrefix(r.URL.Path, "/api/v1/regions/")
		parts := strings.Split(strings.Trim(regionPath, "/"), "/")
		if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
			httpx.WriteError(w, r, apperror.NotFound("REGION_NOT_FOUND", "region not found"))
			return
		}
		regionID, err := localfoodhandler.ParseID(parts[0])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid region id"))
			return
		}
		if len(parts) == 1 {
			appDeps.LocalFoodHandler.RegionDetail(w, r, regionID)
			return
		}
		if len(parts) == 2 && parts[1] == "foods" {
			appDeps.LocalFoodHandler.RegionFoods(w, r, regionID)
			return
		}
		httpx.WriteError(w, r, apperror.NotFound("REGION_NOT_FOUND", "region not found"))
	})
	mux.HandleFunc("/api/v1/foods/", func(w http.ResponseWriter, r *http.Request) {
		foodPath := strings.TrimPrefix(r.URL.Path, "/api/v1/foods/")
		parts := strings.Split(strings.Trim(foodPath, "/"), "/")
		if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
			httpx.WriteError(w, r, apperror.NotFound("FOOD_NOT_FOUND", "food item not found"))
			return
		}
		foodID, err := localfoodhandler.ParseID(parts[0])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid food id"))
			return
		}
		if len(parts) == 1 {
			appDeps.LocalFoodHandler.FoodDetail(w, r, foodID)
			return
		}
		if len(parts) == 2 && parts[1] == "shops" {
			appDeps.LocalFoodHandler.FoodShops(w, r, foodID)
			return
		}
		httpx.WriteError(w, r, apperror.NotFound("FOOD_NOT_FOUND", "food item not found"))
	})
	mux.HandleFunc("/api/v1/food-shops/", func(w http.ResponseWriter, r *http.Request) {
		foodShopPath := strings.TrimPrefix(r.URL.Path, "/api/v1/food-shops/")
		parts := strings.Split(strings.Trim(foodShopPath, "/"), "/")
		if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
			httpx.WriteError(w, r, apperror.NotFound("FOOD_SHOP_NOT_FOUND", "food shop relation not found"))
			return
		}
		foodShopID, err := localfoodhandler.ParseID(parts[0])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid food shop id"))
			return
		}
		if len(parts) == 2 && parts[1] == "status-logs" {
			appDeps.LocalFoodHandler.CreateSupplyStatusLog(w, r, foodShopID)
			return
		}
		httpx.WriteError(w, r, apperror.NotFound("FOOD_SHOP_NOT_FOUND", "food shop relation not found"))
	})
	mux.HandleFunc("/api/v1/shops/", func(w http.ResponseWriter, r *http.Request) {
		shopPath := strings.TrimPrefix(r.URL.Path, "/api/v1/shops/")
		parts := strings.Split(strings.Trim(shopPath, "/"), "/")
		if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
			httpx.WriteError(w, r, apperror.NotFound("SHOP_NOT_FOUND", "shop not found"))
			return
		}
		shopID, err := localfoodhandler.ParseID(parts[0])
		if err != nil {
			httpx.WriteError(w, r, apperror.InvalidArgument("invalid shop id"))
			return
		}
		if len(parts) == 1 {
			appDeps.LocalFoodHandler.ShopDetail(w, r, shopID)
			return
		}
		if len(parts) == 2 && parts[1] == "evidence" {
			appDeps.LocalFoodHandler.ShopEvidence(w, r, shopID)
			return
		}
		if len(parts) == 2 && parts[1] == "certifications" {
			appDeps.LocalFoodHandler.ShopCertifications(w, r, shopID)
			return
		}
		if len(parts) == 2 && parts[1] == "updates" {
			appDeps.LocalFoodHandler.ShopUpdates(w, r, shopID)
			return
		}
		httpx.WriteError(w, r, apperror.NotFound("SHOP_NOT_FOUND", "shop not found"))
	})

	return middleware.Chain(
		mux,
		middleware.RequestID(),
		middleware.Recover(appDeps.Logger),
		middleware.MaxBodyBytes(appDeps.Config.MaxBodyBytes),
		middleware.CORS(appDeps.Config.AllowedOrigins),
		middleware.RequestLog(appDeps.Logger),
		middleware.Auth(appDeps.Config),
	)
}
