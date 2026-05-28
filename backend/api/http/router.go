package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	arrivalhandler "dianzhu/backend/internal/arrival/handler"
	contenthandler "dianzhu/backend/internal/content/handler"
	opsadminhandler "dianzhu/backend/internal/ops_admin/handler"
	"dianzhu/backend/internal/place/handler"
	profilehandler "dianzhu/backend/internal/profile/handler"
	"dianzhu/backend/internal/shared/apperror"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
	"dianzhu/backend/internal/shared/httpx"
	"dianzhu/backend/internal/shared/middleware"
)

type Dependencies struct {
	Config          config.Config
	Logger          *slog.Logger
	PostgresStatus  deps.Status
	RedisStatus     deps.Status
	PlaceHandler    *handler.Handler
	ArrivalHandler  *arrivalhandler.Handler
	ContentHandler  *contenthandler.Handler
	ProfileHandler  *profilehandler.Handler
	OpsAdminHandler *opsadminhandler.Handler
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

	mux.HandleFunc("/api/v1/map/viewport", appDeps.PlaceHandler.Viewport)
	mux.HandleFunc("/api/v1/search", appDeps.PlaceHandler.Search)
	mux.HandleFunc("/api/v1/profile/me", appDeps.ProfileHandler.Summary)
	mux.HandleFunc("/api/v1/profile/me/arrivals", appDeps.ProfileHandler.Arrivals)
	mux.HandleFunc("/api/v1/profile/me/lords", appDeps.ProfileHandler.Lords)
	mux.HandleFunc("/api/v1/profile/me/saved-places", appDeps.ProfileHandler.SavedPlaces)
	mux.HandleFunc("/api/v1/profile/me/saved-places/", appDeps.ProfileHandler.SavedPlace)
	mux.HandleFunc("/api/v1/ops-admin/overview", appDeps.OpsAdminHandler.Overview)
	mux.HandleFunc("/api/v1/ops-admin/risk-records", appDeps.OpsAdminHandler.RiskRecords)
	mux.HandleFunc("/api/v1/ops-admin/activities", appDeps.OpsAdminHandler.Activities)
	mux.HandleFunc("/api/v1/ops-admin/review-records", appDeps.OpsAdminHandler.ReviewRecords)
	mux.HandleFunc("/api/v1/places/", func(w http.ResponseWriter, r *http.Request) {
		placePath := strings.TrimPrefix(r.URL.Path, "/api/v1/places/")
		placePath = strings.TrimSpace(placePath)
		if placePath == "" {
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}
		parts := strings.Split(placePath, "/")
		placeID := strings.TrimSpace(parts[0])
		if placeID == "" {
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}

		if len(parts) == 1 {
			appDeps.PlaceHandler.Detail(w, r, placeID)
			return
		}

		switch {
		case len(parts) == 2 && parts[1] == "arrival-check":
			appDeps.ArrivalHandler.Check(w, r, placeID)
			return
		case len(parts) == 2 && parts[1] == "consensus-summary":
			appDeps.ContentHandler.ConsensusSummary(w, r, placeID)
			return
		case len(parts) == 2 && parts[1] == "guides":
			appDeps.ContentHandler.CreateGuide(w, r, placeID)
			return
		case len(parts) == 2 && parts[1] == "tags":
			appDeps.ContentHandler.CreateTag(w, r, placeID)
			return
		case len(parts) == 4 && parts[1] == "tags" && parts[3] == "support":
			tagID, err := contenthandler.ParseTagID(parts[2])
			if err != nil {
				httpx.WriteError(w, r, apperror.InvalidArgument("invalid tag id"))
				return
			}
			appDeps.ContentHandler.SupportTag(w, r, placeID, tagID)
			return
		case len(parts) == 4 && parts[1] == "tags" && parts[3] == "object":
			tagID, err := contenthandler.ParseTagID(parts[2])
			if err != nil {
				httpx.WriteError(w, r, apperror.InvalidArgument("invalid tag id"))
				return
			}
			appDeps.ContentHandler.ObjectTag(w, r, placeID, tagID)
			return
		case len(parts) == 3 && parts[1] == "lord" && parts[2] == "challenge":
			appDeps.ContentHandler.ChallengeLord(w, r, placeID)
			return
		default:
			httpx.WriteError(w, r, apperror.New(http.StatusNotFound, "PLACE_NOT_FOUND", "place not found"))
			return
		}
	})

	return middleware.Chain(
		mux,
		middleware.RequestID(),
		middleware.Recover(appDeps.Logger),
		middleware.CORS(appDeps.Config.AllowedOrigins),
		middleware.RequestLog(appDeps.Logger),
	)
}
