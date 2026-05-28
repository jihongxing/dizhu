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
	arrivalhandler "dianzhu/backend/internal/arrival/handler"
	arrivalservice "dianzhu/backend/internal/arrival/service"
	contenthandler "dianzhu/backend/internal/content/handler"
	contentservice "dianzhu/backend/internal/content/service"
	opsadminhandler "dianzhu/backend/internal/ops_admin/handler"
	opsadminservice "dianzhu/backend/internal/ops_admin/service"
	"dianzhu/backend/internal/place/handler"
	"dianzhu/backend/internal/place/repository"
	placeservice "dianzhu/backend/internal/place/service"
	profilehandler "dianzhu/backend/internal/profile/handler"
	profileservice "dianzhu/backend/internal/profile/service"
	"dianzhu/backend/internal/runtime/state"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
)

func TestMainChainFlow(t *testing.T) {
	router := testRouter()

	arrivalPayload := map[string]any{
		"lat":                31.2301,
		"lng":                121.4584,
		"accuracy":           18.5,
		"device_fingerprint": "integration-device",
		"timestamp":          time.Now().Format(time.RFC3339),
	}

	arrivalResult := performJSON(t, router, http.MethodPost, "/api/v1/places/bridge-coffee/arrival-check", arrivalPayload)
	token := readString(t, arrivalResult, "arrival_token")
	if token == "" {
		t.Fatalf("expected arrival token, got %#v", arrivalResult)
	}

	tagResult := performJSON(t, router, http.MethodPost, "/api/v1/places/bridge-coffee/tags", map[string]any{
		"dimension":     "scene",
		"tag_name":      "#integration-tag",
		"arrival_token": token,
	})
	tagID := int(readNumber(t, tagResult, "tag_id"))

	performJSON(t, router, http.MethodPost, "/api/v1/places/bridge-coffee/tags/"+strconv.Itoa(tagID)+"/support", map[string]any{
		"arrival_token": token,
		"source":        "integration",
	})

	performJSON(t, router, http.MethodPost, "/api/v1/places/bridge-coffee/guides", map[string]any{
		"guide_text":    "integration guide",
		"arrival_token": token,
	})

	summary := performJSON(t, router, http.MethodGet, "/api/v1/places/bridge-coffee/consensus-summary", nil)
	topTags, ok := summary["top_tags"].([]any)
	if !ok || len(topTags) == 0 {
		t.Fatalf("expected top_tags, got %#v", summary["top_tags"])
	}

	profile := performJSON(t, router, http.MethodGet, "/api/v1/profile/me", nil)
	if got := readNumber(t, profile, "tag_count"); got < 1 {
		t.Fatalf("expected tag_count >= 1, got %v", got)
	}
}

func TestOpsAdminEndpoints(t *testing.T) {
	router := testRouter()

	performJSON(t, router, http.MethodPost, "/api/v1/places/bridge-coffee/arrival-check", map[string]any{
		"lat":                0,
		"lng":                0,
		"accuracy":           999,
		"device_fingerprint": "risk-device",
		"timestamp":          time.Now().Format(time.RFC3339),
	})

	overview := performJSON(t, router, http.MethodGet, "/api/v1/ops-admin/overview", nil)
	if got := readNumber(t, overview, "places_count"); got < 1 {
		t.Fatalf("expected places_count >= 1, got %v", got)
	}

	riskRecords := performJSON(t, router, http.MethodGet, "/api/v1/ops-admin/risk-records?limit=5", nil)
	items, ok := riskRecords["items"].([]any)
	if !ok || len(items) == 0 {
		t.Fatalf("expected risk records, got %#v", riskRecords)
	}
}

func TestPlaceDecisionFiltersAffectViewportAndSearch(t *testing.T) {
	router := testRouter()

	viewport := performJSON(t, router, http.MethodGet, "/api/v1/map/viewport?cityCode=shanghai&intent=photo&scene=photo&sort=best-now", nil)
	viewportItems, ok := viewport["items"].([]any)
	if !ok || len(viewportItems) == 0 {
		t.Fatalf("expected filtered viewport items, got %#v", viewport["items"])
	}
	firstViewportItem, ok := viewportItems[0].(map[string]any)
	if !ok {
		t.Fatalf("expected viewport item object, got %#v", viewportItems[0])
	}
	if got := firstViewportItem["category"]; got != "SHOOT" {
		t.Fatalf("expected photo intent to prioritize SHOOT, got %#v", got)
	}

	search := performJSON(t, router, http.MethodGet, "/api/v1/search?cityCode=shanghai&access=walk&trust=verified&sort=distance", nil)
	searchItems, ok := search["items"].([]any)
	if !ok || len(searchItems) == 0 {
		t.Fatalf("expected filtered search items, got %#v", search["items"])
	}
	for _, item := range searchItems {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("expected search item object, got %#v", item)
		}
		if distance := readNumber(t, row, "distance_km"); distance > 0.8 {
			t.Fatalf("expected walkable item, got distance %v", distance)
		}
		if verified, ok := row["verified"].(bool); !ok || !verified {
			t.Fatalf("expected verified item, got %#v", row["verified"])
		}
	}
}

func TestDecisionProfileDrivesFiltersAndDetail(t *testing.T) {
	router := testRouter()

	freeSearch := performJSON(t, router, http.MethodGet, "/api/v1/search?cityCode=shanghai&budget=free&sort=consensus", nil)
	freeItems, ok := freeSearch["items"].([]any)
	if !ok || len(freeItems) == 0 {
		t.Fatalf("expected free budget items, got %#v", freeSearch["items"])
	}
	for _, item := range freeItems {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("expected search item object, got %#v", item)
		}
		category := row["category"]
		if category != "SHOOT" && category != "REST" {
			t.Fatalf("expected structured free budget to return free places, got category %#v", category)
		}
	}

	detail := performJSON(t, router, http.MethodGet, "/api/v1/places/bridge-coffee", nil)
	profile, ok := detail["decision_profile"].(map[string]any)
	if !ok {
		t.Fatalf("expected decision_profile object, got %#v", detail["decision_profile"])
	}
	if got := profile["budget_level"]; got != "low" {
		t.Fatalf("expected bridge coffee low budget profile, got %#v", got)
	}
	intentTags, ok := profile["intent_tags"].([]any)
	if !ok || !containsAnyValue(intentTags, "stay") {
		t.Fatalf("expected stay intent in profile, got %#v", profile["intent_tags"])
	}
	evidence, ok := profile["evidence"].(map[string]any)
	if !ok || len(evidence) == 0 {
		t.Fatalf("expected profile evidence, got %#v", profile["evidence"])
	}
}

func TestOpsAdminReviewRecordsExposeProfileConflicts(t *testing.T) {
	router := testRouter()

	response := performJSON(t, router, http.MethodGet, "/api/v1/ops-admin/review-records?limit=10", nil)
	items, ok := response["items"].([]any)
	if !ok {
		t.Fatalf("expected review items array, got %#v", response["items"])
	}
	if len(items) == 0 {
		t.Fatalf("expected at least one review record from seed profile conflicts")
	}
}

func TestSearchSupportsForeignFriendlyAndEmptyResults(t *testing.T) {
	router := testRouter()

	foreignSearch := performJSON(t, router, http.MethodGet, "/api/v1/search?q=english&audience=foreign-friendly", nil)
	foreignItems, ok := foreignSearch["items"].([]any)
	if !ok || len(foreignItems) == 0 {
		t.Fatalf("expected foreign-friendly search items, got %#v", foreignSearch["items"])
	}
	for _, item := range foreignItems {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("expected search item object, got %#v", item)
		}
		tags, ok := row["audience_tags"].([]any)
		if !ok || !containsAnyValue(tags, "foreign-friendly") {
			t.Fatalf("expected foreign-friendly audience tag, got %#v", row["audience_tags"])
		}
		highlights, ok := row["highlight_tags"].([]any)
		if !ok || len(highlights) == 0 {
			t.Fatalf("expected real highlight tags, got %#v", row["highlight_tags"])
		}
	}

	emptySearch := performJSON(t, router, http.MethodGet, "/api/v1/search?q=definitely-not-a-real-place", nil)
	if got := readNumber(t, emptySearch, "total"); got != 0 {
		t.Fatalf("expected no illegal fallback results, got total %v", got)
	}
	emptyItems, ok := emptySearch["items"].([]any)
	if !ok || len(emptyItems) != 0 {
		t.Fatalf("expected empty items, got %#v", emptySearch["items"])
	}
}

func TestSearchInsightSupportsSuggestionsPinyinFallbackAndHotTerms(t *testing.T) {
	router := testRouter()

	correction := performJSON(t, router, http.MethodGet, "/api/v1/search?q=coffe", nil)
	if got := correction["did_you_mean"]; got != "coffee" {
		t.Fatalf("expected did_you_mean coffee, got %#v", got)
	}
	correctionItems := readArray(t, correction, "items")
	if len(correctionItems) == 0 {
		t.Fatalf("expected typo-corrected coffee search to return places, got %#v", correction["items"])
	}
	if !containsSuggestionValue(readArray(t, correction, "suggestions"), "coffee") {
		t.Fatalf("expected coffee suggestion, got %#v", correction["suggestions"])
	}

	pinyin := performJSON(t, router, http.MethodGet, "/api/v1/search?q=jingan", nil)
	if got := pinyin["search_scope"]; got != "district" {
		t.Fatalf("expected jingan search scope district, got %#v", got)
	}
	if !containsSearchItemField(readArray(t, pinyin, "items"), "district", "静安") {
		t.Fatalf("expected pinyin search to return Jing'an places, got %#v", pinyin["items"])
	}

	empty := performJSON(t, router, http.MethodGet, "/api/v1/search?q=definitely-not-a-real-place", nil)
	if got := readNumber(t, empty, "total"); got != 0 {
		t.Fatalf("expected empty precise search results, got total %v", got)
	}
	if items := readArray(t, empty, "items"); len(items) != 0 {
		t.Fatalf("expected no illegal search items, got %#v", items)
	}
	if hints := readArray(t, empty, "empty_hints"); len(hints) == 0 {
		t.Fatalf("expected empty search hints, got %#v", empty["empty_hints"])
	}
	fallbackItems := readArray(t, empty, "fallback_items")
	if len(fallbackItems) == 0 {
		t.Fatalf("expected real fallback places, got %#v", empty["fallback_items"])
	}
	for _, item := range fallbackItems {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("expected fallback search item object, got %#v", item)
		}
		if id := readNumber(t, row, "place_id"); id <= 0 {
			t.Fatalf("expected real fallback place id, got %#v", row["place_id"])
		}
	}

	performJSON(t, router, http.MethodGet, "/api/v1/search?q=coffee", nil)
	hot := performJSON(t, router, http.MethodGet, "/api/v1/search?q=coffee", nil)
	if !containsSuggestionWithMinCount(readArray(t, hot, "hot_terms"), "coffee", 2) {
		t.Fatalf("expected coffee hot term count >= 2, got %#v", hot["hot_terms"])
	}
	if !containsSuggestionValue(readArray(t, hot, "recent_terms"), "coffee") {
		t.Fatalf("expected coffee recent term, got %#v", hot["recent_terms"])
	}
}

func TestSavedPlaceToggle(t *testing.T) {
	router := testRouter()

	initial := performJSON(t, router, http.MethodGet, "/api/v1/profile/me/saved-places/bridge-coffee", nil)
	if saved, ok := initial["saved"].(bool); !ok || !saved {
		t.Fatalf("expected bridge coffee to be initially saved, got %#v", initial["saved"])
	}

	removed := performJSON(t, router, http.MethodDelete, "/api/v1/profile/me/saved-places/bridge-coffee", nil)
	if saved, ok := removed["saved"].(bool); !ok || saved {
		t.Fatalf("expected bridge coffee to be unsaved, got %#v", removed["saved"])
	}

	saved := performJSON(t, router, http.MethodPut, "/api/v1/profile/me/saved-places/bridge-coffee", nil)
	if savedValue, ok := saved["saved"].(bool); !ok || !savedValue {
		t.Fatalf("expected bridge coffee to be saved, got %#v", saved["saved"])
	}
}

func testRouter() http.Handler {
	store := state.New()
	placeRepository := repository.NewMemoryRepository(store)
	placeHandler := handler.New(placeservice.New(placeRepository))
	arrivalHandler := arrivalhandler.New(arrivalservice.New(store))
	contentHandler := contenthandler.New(contentservice.New(store))
	profileHandler := profilehandler.New(profileservice.New(store))
	opsHandler := opsadminhandler.New(opsadminservice.New(store))

	return httpapi.NewRouter(httpapi.Dependencies{
		Config: config.Config{
			Name:           "dianzhu-api",
			Version:        "test",
			Env:            "test",
			Port:           "8082",
			AllowedOrigins: []string{"http://127.0.0.1:5174"},
		},
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		PostgresStatus:  deps.Status{Enabled: false, State: deps.StateDisabled},
		RedisStatus:     deps.Status{Enabled: false, State: deps.StateDisabled},
		PlaceHandler:    placeHandler,
		ArrivalHandler:  arrivalHandler,
		ContentHandler:  contentHandler,
		ProfileHandler:  profileHandler,
		OpsAdminHandler: opsHandler,
	})
}

func performJSON(t *testing.T, handler http.Handler, method string, path string, payload any) map[string]any {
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

func readString(t *testing.T, payload map[string]any, key string) string {
	t.Helper()
	value, ok := payload[key].(string)
	if !ok {
		t.Fatalf("expected %s string, got %#v", key, payload[key])
	}
	return value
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

func containsSuggestionValue(items []any, expected string) bool {
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if row["value"] == expected || row["label"] == expected {
			return true
		}
	}
	return false
}

func containsSuggestionWithMinCount(items []any, expected string, minCount float64) bool {
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if row["value"] != expected && row["label"] != expected {
			continue
		}
		count, ok := row["count"].(float64)
		if ok && count >= minCount {
			return true
		}
	}
	return false
}

func containsSearchItemField(items []any, field string, expected string) bool {
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if row[field] == expected {
			return true
		}
	}
	return false
}

func containsAnyValue(items []any, expected string) bool {
	for _, item := range items {
		if item == expected {
			return true
		}
	}
	return false
}
