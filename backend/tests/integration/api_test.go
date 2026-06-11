package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	httpapi "dianzhu/backend/api/http"
	localfoodhandler "dianzhu/backend/internal/localfood/handler"
	localfoodrepository "dianzhu/backend/internal/localfood/repository"
	localfoodservice "dianzhu/backend/internal/localfood/service"
	profilehandler "dianzhu/backend/internal/profile/handler"
	profileservice "dianzhu/backend/internal/profile/service"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
	"dianzhu/backend/internal/user"
)

func TestLocalFoodReadAPIs(t *testing.T) {
	router := testRouter()

	regions := performJSON(t, router, http.MethodGet, "/api/v1/regions", nil)
	regionItems := readArray(t, regions, "items")
	if len(regionItems) == 0 {
		t.Fatalf("expected regions, got %#v", regions["items"])
	}

	foods := performJSON(t, router, http.MethodGet, "/api/v1/regions/310500/foods", nil)
	foodItems := readArray(t, foods, "items")
	if len(foodItems) < 5 {
		t.Fatalf("expected seeded local foods, got %#v", foods["items"])
	}

	foodDetail := performJSON(t, router, http.MethodGet, "/api/v1/foods/2001", nil)
	if got := foodDetail["name"]; got != "三虾面" {
		t.Fatalf("expected 三虾面 detail, got %#v", got)
	}
	supplySummary, ok := foodDetail["supply_summary"].(map[string]any)
	if !ok || supplySummary["primary_status"] != "available" {
		t.Fatalf("expected available supply summary, got %#v", foodDetail["supply_summary"])
	}
	shopCandidates := readArray(t, foodDetail, "shop_candidates")
	if len(shopCandidates) == 0 {
		t.Fatalf("expected food shop candidates, got %#v", foodDetail["shop_candidates"])
	}
	firstCandidate, ok := shopCandidates[0].(map[string]any)
	if !ok {
		t.Fatalf("expected food shop candidate object, got %#v", shopCandidates[0])
	}
	if firstCandidate["dish_evaluation_summary"] == "" {
		t.Fatalf("expected dish-specific candidate summary, got %#v", firstCandidate)
	}

	foodShops := performJSON(t, router, http.MethodGet, "/api/v1/foods/2001/shops", nil)
	if len(readArray(t, foodShops, "items")) == 0 {
		t.Fatalf("expected food shops, got %#v", foodShops["items"])
	}

	shopDetail := performJSON(t, router, http.MethodGet, "/api/v1/shops/3001", nil)
	if got := shopDetail["name"]; got != "裕兴记观前店" {
		t.Fatalf("expected shop detail, got %#v", got)
	}
	if len(readArray(t, shopDetail, "featured_foods")) == 0 {
		t.Fatalf("expected featured foods, got %#v", shopDetail["featured_foods"])
	}

	shopEvidence := performJSON(t, router, http.MethodGet, "/api/v1/shops/3001/evidence", nil)
	if len(readArray(t, shopEvidence, "items")) == 0 {
		t.Fatalf("expected shop evidence, got %#v", shopEvidence["items"])
	}

	recentEvidence := performJSON(t, router, http.MethodGet, "/api/v1/evidence?limit=2", nil)
	if got := len(readArray(t, recentEvidence, "items")); got != 2 {
		t.Fatalf("expected limited recent evidence, got %d", got)
	}

	discovery := performJSON(t, router, http.MethodGet, "/api/v1/discover?region_id=310500&limit=3", nil)
	discoveryItems := readArray(t, discovery, "items")
	if len(discoveryItems) != 3 {
		t.Fatalf("expected limited discovery leads, got %d", len(discoveryItems))
	}
	firstLead, ok := discoveryItems[0].(map[string]any)
	if !ok {
		t.Fatalf("expected discovery item object, got %#v", discoveryItems[0])
	}
	if firstLead["lead_type"] == "" || firstLead["region"] == nil {
		t.Fatalf("expected typed discovery lead with region, got %#v", firstLead)
	}
}

func TestLocalFoodSearch(t *testing.T) {
	router := testRouter()

	localFood := performJSON(t, router, http.MethodGet, "/api/v1/search?scope=local-food&q=三虾", nil)
	if got := readNumber(t, localFood, "total"); got < 1 {
		t.Fatalf("expected local-food search results, got %#v", localFood)
	}
	items := readArray(t, localFood, "items")
	first, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("expected local-food search item object, got %#v", items[0])
	}
	if got := first["type"]; got != "food_item" {
		t.Fatalf("expected food item result first, got %#v", got)
	}
}

func TestLocalFoodEvidenceAndStatusWrites(t *testing.T) {
	router := testRouter()

	createdEvidence := performJSON(t, router, http.MethodPost, "/api/v1/evidence", map[string]any{
		"hunter_id":        8001,
		"food_item_id":     2001,
		"shop_id":          3001,
		"visited_at":       time.Now().Add(-30 * time.Minute).UTC().Format(time.RFC3339),
		"ordered_items":    []string{"三虾面"},
		"price_paid":       "¥138",
		"recommendation":   "recommend",
		"reason":           "今天上午仍可点，虾脑香气足，店员提醒午后可能售罄。",
		"locality_comment": "适合判断今年三虾面状态。",
		"tourist_comment":  "外地用户建议上午去。",
		"status_observed":  "available",
		"is_repeat_visit":  true,
	})
	if got := createdEvidence["food_name"]; got != "三虾面" {
		t.Fatalf("expected created evidence food name, got %#v", got)
	}
	if got := createdEvidence["shop_name"]; got != "裕兴记观前店" {
		t.Fatalf("expected created evidence shop name, got %#v", got)
	}

	shopEvidence := performJSON(t, router, http.MethodGet, "/api/v1/shops/3001/evidence", nil)
	if got := len(readArray(t, shopEvidence, "items")); got < 2 {
		t.Fatalf("expected new shop evidence to be visible, got %d", got)
	}

	discovery := performJSON(t, router, http.MethodGet, "/api/v1/discover?region_id=310500&type=repeat_visit&limit=1", nil)
	discoveryItems := readArray(t, discovery, "items")
	if len(discoveryItems) != 1 {
		t.Fatalf("expected created evidence to create discovery lead, got %d", len(discoveryItems))
	}
	lead, ok := discoveryItems[0].(map[string]any)
	if !ok || lead["title"] == "" || lead["evidence"] == nil {
		t.Fatalf("expected discovery lead with matched evidence, got %#v", discoveryItems[0])
	}

	statusLog := performJSON(t, router, http.MethodPost, "/api/v1/food-shops/4001/status-logs", map[string]any{
		"status":      "sold_out_today",
		"source_type": "hunter",
		"source_id":   8001,
		"note":        "13:20 到店，三虾面已经售罄。",
	})
	if got := statusLog["status"]; got != "sold_out_today" {
		t.Fatalf("expected status log status, got %#v", got)
	}

	foodDetail := performJSON(t, router, http.MethodGet, "/api/v1/foods/2001", nil)
	candidates := readArray(t, foodDetail, "shop_candidates")
	first, ok := candidates[0].(map[string]any)
	if !ok {
		t.Fatalf("expected shop candidate object, got %#v", candidates[0])
	}
	if got := first["current_supply_status"]; got != "sold_out_today" {
		t.Fatalf("expected latest status snapshot to update, got %#v", got)
	}
}

func TestLocalFoodSavedItemsAndSubscriptions(t *testing.T) {
	router := testRouter()

	savedItems := performJSON(t, router, http.MethodGet, "/api/v1/profile/me/saved-items", nil)
	if got := len(readArray(t, savedItems, "items")); got < 2 {
		t.Fatalf("expected seeded saved local-food items, got %d", got)
	}

	savedState := performJSON(t, router, http.MethodPost, "/api/v1/profile/me/saved-items", map[string]any{
		"target_type": "shop",
		"target_id":   3002,
	})
	if saved, ok := savedState["saved"].(bool); !ok || !saved {
		t.Fatalf("expected saved item state, got %#v", savedState)
	}

	checkedState := performJSON(t, router, http.MethodGet, "/api/v1/profile/me/saved-items/shop/3002", nil)
	if saved, ok := checkedState["saved"].(bool); !ok || !saved {
		t.Fatalf("expected saved item lookup, got %#v", checkedState)
	}

	removedState := performJSON(t, router, http.MethodDelete, "/api/v1/profile/me/saved-items/shop/3002", nil)
	if saved, ok := removedState["saved"].(bool); !ok || saved {
		t.Fatalf("expected unsaved item state, got %#v", removedState)
	}

	subscriptions := performJSON(t, router, http.MethodGet, "/api/v1/profile/me/subscriptions", nil)
	if got := len(readArray(t, subscriptions, "items")); got < 2 {
		t.Fatalf("expected seeded subscriptions, got %d", got)
	}

	createdSubscription := performJSON(t, router, http.MethodPost, "/api/v1/profile/me/subscriptions", map[string]any{
		"subscription_type": "shop_updates",
		"target_type":       "shop",
		"target_id":         3001,
		"notify_channel":    "in_app",
	})
	subscriptionID := int64(readNumber(t, createdSubscription, "id"))
	if subscriptionID <= 0 {
		t.Fatalf("expected subscription id, got %#v", createdSubscription)
	}

	deletedSubscription := performJSON(t, router, http.MethodDelete, "/api/v1/profile/me/subscriptions/"+strconv.FormatInt(subscriptionID, 10), nil)
	if deleted, ok := deletedSubscription["deleted"].(bool); !ok || !deleted {
		t.Fatalf("expected deleted subscription state, got %#v", deletedSubscription)
	}
}

func TestEvidenceRejectsOversizedBody(t *testing.T) {
	router := testRouterWithConfig(config.Config{
		Name:           "dianzhu-api",
		Version:        "test",
		Env:            "test",
		Port:           "8082",
		AllowedOrigins: []string{"http://127.0.0.1:5174"},
		MaxBodyBytes:   512,
	})

	oversized := make([]byte, 4096)
	for i := range oversized {
		oversized[i] = 'a'
	}
	payload := map[string]any{
		"hunter_id": 8001,
		"reason":    string(oversized),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/evidence", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized body, got %d %s", rr.Code, rr.Body.String())
	}

	var result map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if code, _ := result["code"].(string); code != "PAYLOAD_TOO_LARGE" {
		t.Fatalf("expected PAYLOAD_TOO_LARGE code, got %#v", result)
	}
}

func TestEvidenceRejectsMalformedJSONWithoutLeakingInternals(t *testing.T) {
	router := testRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/evidence", bytes.NewReader([]byte("{not valid json")))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed JSON, got %d %s", rr.Code, rr.Body.String())
	}

	var result map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	message, _ := result["message"].(string)
	if message != "request body is not valid JSON" {
		t.Fatalf("expected generic message, got %#v", result)
	}
}

func testRouter() http.Handler {
	return testRouterWithConfig(config.Config{
		Name:             "dianzhu-api",
		Version:          "test",
		Env:              "test",
		Port:             "8082",
		AllowedOrigins:   []string{"http://127.0.0.1:5174"},
		ExposeSystemInfo: true,
	})
}

func testRouterWithConfig(cfg config.Config) http.Handler {
	localFoodRepository := localfoodrepository.NewDefaultMemoryRepository()
	localFoodHandler := localfoodhandler.New(localfoodservice.New(localFoodRepository))
	userStore := user.NewStore()
	profileHandler := profilehandler.New(profileservice.New(userStore))

	return httpapi.NewRouter(httpapi.Dependencies{
		Config:           cfg,
		Logger:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		PostgresStatus:   deps.Status{Enabled: false, State: deps.StateDisabled},
		RedisStatus:      deps.Status{Enabled: false, State: deps.StateDisabled},
		LocalFoodHandler: localFoodHandler,
		ProfileHandler:   profileHandler,
	})
}

func performJSON(t *testing.T, handler http.Handler, method string, path string, payload any) map[string]any {
	t.Helper()
	return performJSONWithHeaders(t, handler, method, path, payload, nil)
}

func performJSONWithHeaders(t *testing.T, handler http.Handler, method string, path string, payload any, headers map[string]string) map[string]any {
	t.Helper()

	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code >= 400 {
		t.Fatalf("%s %s failed: %d %s", method, path, rr.Code, rr.Body.String())
	}

	var result map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return result
}

func readNumber(t *testing.T, payload map[string]any, key string) float64 {
	t.Helper()
	value, ok := payload[key].(float64)
	if !ok {
		t.Fatalf("expected %s number, got %#v", key, payload[key])
	}
	return value
}

func readArray(t *testing.T, payload map[string]any, key string) []any {
	t.Helper()
	value, ok := payload[key].([]any)
	if !ok {
		t.Fatalf("expected %s array, got %#v", key, payload[key])
	}
	return value
}
