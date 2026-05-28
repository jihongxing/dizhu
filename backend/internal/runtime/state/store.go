package state

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dianzhu/backend/internal/place/model"
	"dianzhu/backend/internal/seeddata"
	"github.com/google/uuid"
)

const DefaultUserID int64 = 101

type User struct {
	ID                int64
	Nickname          string
	AvatarURL         string
	Bio               string
	PreferredLanguage string
	CityCode          string
}

type ArrivalInput struct {
	Latitude          float64   `json:"lat"`
	Longitude         float64   `json:"lng"`
	Accuracy          float64   `json:"accuracy"`
	DeviceFingerprint string    `json:"device_fingerprint"`
	Timestamp         time.Time `json:"timestamp"`
}

type ArrivalResult struct {
	PlaceID          int64   `json:"place_id"`
	ArrivalType      string  `json:"arrival_type"`
	DistanceMeters   float64 `json:"distance_meters"`
	RiskScore        float64 `json:"risk_score"`
	ArrivalToken     string  `json:"arrival_token"`
	ExpiresInSeconds int     `json:"expires_in_seconds"`
}

type TagResult struct {
	TagID              int64   `json:"tag_id"`
	ActionType         string  `json:"action_type,omitempty"`
	Status             string  `json:"status,omitempty"`
	WeightValue        float64 `json:"weight_value,omitempty"`
	SupportWeightSum   float64 `json:"support_weight_sum,omitempty"`
	ObjectionWeightSum float64 `json:"objection_weight_sum,omitempty"`
	TagNetScore        float64 `json:"tag_net_score,omitempty"`
	TagStatus          string  `json:"tag_status,omitempty"`
}

type GuideResult struct {
	GuideID          int64   `json:"guide_id"`
	Status           string  `json:"status"`
	SupportWeightSum float64 `json:"support_weight_sum"`
}

type ConsensusSummary struct {
	PlaceID           int64          `json:"place_id"`
	CurrentLord       ConsensusLord  `json:"current_lord"`
	CurrentGuide      ConsensusGuide `json:"current_guide"`
	Tags              []ConsensusTag `json:"tags"`
	ChallengeEligible bool           `json:"challenge_eligible"`
	UserWeight        float64        `json:"user_weight"`
	ArrivalContext    string         `json:"arrival_context"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type ConsensusLord struct {
	UserID    int64   `json:"user_id"`
	Nickname  string  `json:"nickname"`
	LordScore float64 `json:"lord_score"`
}

type ConsensusGuide struct {
	GuideID   int64  `json:"guide_id"`
	GuideText string `json:"guide_text"`
}

type ConsensusTag struct {
	TagID     int64   `json:"tag_id"`
	Dimension string  `json:"dimension"`
	TagName   string  `json:"tag_name"`
	Status    string  `json:"status"`
	NetScore  float64 `json:"net_score"`
}

type ChallengeResult struct {
	PlaceID          int64   `json:"place_id"`
	CurrentLordID    int64   `json:"current_lord_id"`
	ChallengerID     int64   `json:"challenger_id"`
	CurrentLordScore float64 `json:"current_lord_score"`
	ChallengerScore  float64 `json:"challenger_score"`
	ReplaceThreshold float64 `json:"replace_threshold"`
	Replaced         bool    `json:"replaced"`
}

type ProfileSummary struct {
	UserID          int64   `json:"user_id"`
	Nickname        string  `json:"nickname"`
	AvatarURL       string  `json:"avatar_url,omitempty"`
	Bio             string  `json:"bio,omitempty"`
	PreferredLang   string  `json:"preferred_language"`
	CityCode        string  `json:"city_code"`
	ArrivalCount    int     `json:"arrival_count"`
	LordCount       int     `json:"lord_count"`
	TagCount        int     `json:"tag_count"`
	SavedCount      int     `json:"saved_count"`
	SavedPlaceCount int     `json:"saved_place_count"`
	UserWeight      float64 `json:"user_weight"`
}

type ProfileArrivalItem struct {
	ArrivalID      int64     `json:"arrival_id"`
	PlaceID        int64     `json:"place_id"`
	PlaceName      string    `json:"place_name"`
	ArrivalType    string    `json:"arrival_type"`
	DistanceMeters float64   `json:"distance_meters"`
	CreatedAt      time.Time `json:"created_at"`
}

type ProfileLordItem struct {
	PlaceID       int64   `json:"place_id"`
	PlaceName     string  `json:"place_name"`
	LordScore     float64 `json:"lord_score"`
	CurrentStatus string  `json:"current_status"`
}

type SavedPlaceItem struct {
	PlaceID   int64  `json:"place_id"`
	PlaceName string `json:"place_name"`
	Category  string `json:"category"`
	District  string `json:"district"`
	ImageURL  string `json:"image_url"`
}

type SavedPlaceState struct {
	PlaceID int64 `json:"place_id"`
	Saved   bool  `json:"saved"`
}

type AdminOverview struct {
	UsersCount        int `json:"users_count"`
	PlacesCount       int `json:"places_count"`
	ArrivalsCount     int `json:"arrivals_count"`
	TagsCount         int `json:"tags_count"`
	GuidesCount       int `json:"guides_count"`
	ActiveTokensCount int `json:"active_tokens_count"`
}

type AdminRiskRecord struct {
	ArrivalID         int64     `json:"arrival_id"`
	UserID            int64     `json:"user_id"`
	PlaceID           int64     `json:"place_id"`
	PlaceName         string    `json:"place_name"`
	ArrivalType       string    `json:"arrival_type"`
	RiskScore         float64   `json:"risk_score"`
	DeviceFingerprint string    `json:"device_fingerprint"`
	CreatedAt         time.Time `json:"created_at"`
}

type AdminActivityRecord struct {
	Kind      string    `json:"kind"`
	PlaceID   int64     `json:"place_id"`
	PlaceName string    `json:"place_name"`
	ActorID   int64     `json:"actor_id"`
	Summary   string    `json:"summary"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminReviewRecord struct {
	PlaceID      int64     `json:"place_id"`
	PlaceName    string    `json:"place_name"`
	ReviewStatus string    `json:"review_status"`
	ReviewFlags  []string  `json:"review_flags"`
	Confidence   float64   `json:"confidence"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type searchTermState struct {
	Label     string
	Value     string
	Kind      string
	Count     int
	LastSeen  time.Time
	LastTotal int
}

type Store struct {
	mu             sync.RWMutex
	searchMu       sync.Mutex
	users          map[int64]*User
	places         map[int64]*placeState
	placesBySlug   map[string]*placeState
	arrivals       []*arrivalRecord
	arrivalTokens  map[string]*arrivalToken
	savedPlaces    map[int64][]int64
	searchTerms    map[string]*searchTermState
	recentSearches []model.SearchSuggestion
	nextArrivalID  int64
	nextTagID      int64
	nextGuideID    int64
	logCounter     int64
}

type placeState struct {
	base         model.Place
	tags         []*tagState
	guides       []*guideState
	lordScores   map[int64]float64
	currentLord  int64
	currentGuide int64
	profile      model.DecisionProfile
}

type tagState struct {
	ID               int64
	PlaceID          int64
	CreatorID        int64
	Dimension        string
	TagName          string
	Status           string
	SupportWeightSum float64
	ObjectWeightSum  float64
	UpdatedAt        time.Time
	CreatedAt        time.Time
}

type guideState struct {
	ID               int64
	PlaceID          int64
	CreatorID        int64
	Text             string
	Status           string
	SupportWeightSum float64
	UpdatedAt        time.Time
	CreatedAt        time.Time
}

type arrivalRecord struct {
	ID                int64
	UserID            int64
	PlaceID           int64
	ArrivalType       string
	DistanceMeters    float64
	RiskScore         float64
	DeviceFingerprint string
	Latitude          float64
	Longitude         float64
	CreatedAt         time.Time
}

type arrivalToken struct {
	Token       string
	UserID      int64
	PlaceID     int64
	ArrivalType string
	ExpiresAt   time.Time
}

func New() *Store {
	store := &Store{
		users:         map[int64]*User{},
		places:        map[int64]*placeState{},
		placesBySlug:  map[string]*placeState{},
		arrivalTokens: map[string]*arrivalToken{},
		savedPlaces:   map[int64][]int64{},
		searchTerms:   map[string]*searchTermState{},
		nextArrivalID: 1,
		nextTagID:     90000,
		nextGuideID:   50000,
	}
	store.seed()
	return store
}

func (s *Store) seed() {
	s.users[DefaultUserID] = &User{
		ID:                DefaultUserID,
		Nickname:          "今天在场",
		AvatarURL:         "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=256&q=80",
		Bio:               "真实到场后再发言，偏爱下午与夜里更有节奏的地点。",
		PreferredLanguage: "zh-CN",
		CityCode:          "shanghai",
	}

	for _, place := range seeddata.DefaultPlaces() {
		seededAt := time.Now().Add(-time.Duration(place.ID%9) * 24 * time.Hour)
		if _, ok := s.users[place.CurrentLordID]; !ok {
			s.users[place.CurrentLordID] = &User{
				ID:                place.CurrentLordID,
				Nickname:          place.CurrentLordName,
				Bio:               "首批种子地主",
				PreferredLanguage: "zh-CN",
				CityCode:          place.CityCode,
			}
		}

		ps := &placeState{
			base:       place,
			lordScores: map[int64]float64{},
		}

		ps.currentLord = place.CurrentLordID
		ps.lordScores[place.CurrentLordID] = 88 + float64(len(place.TopTags))

		for index, summary := range place.TopTags {
			s.nextTagID++
			ps.tags = append(ps.tags, &tagState{
				ID:               s.nextTagID,
				PlaceID:          place.ID,
				CreatorID:        place.CurrentLordID,
				Dimension:        dimensionByIndex(index),
				TagName:          summary.Title,
				Status:           "REINFORCED",
				SupportWeightSum: 10 - float64(index),
				ObjectWeightSum:  float64(index) * 0.8,
				CreatedAt:        seededAt,
				UpdatedAt:        seededAt,
			})
		}

		s.nextGuideID++
		guide := &guideState{
			ID:               s.nextGuideID,
			PlaceID:          place.ID,
			CreatorID:        place.CurrentLordID,
			Text:             place.CurrentGuideText,
			Status:           "ACTIVE",
			SupportWeightSum: 10.5,
			CreatedAt:        seededAt,
			UpdatedAt:        seededAt,
		}
		ps.guides = append(ps.guides, guide)
		ps.currentGuide = guide.ID
		s.refreshDecisionProfileLocked(ps, seededAt)

		s.places[place.ID] = ps
		s.placesBySlug[place.Slug] = ps
	}

	s.savedPlaces[DefaultUserID] = []int64{1001, 1003}
}

func (s *Store) ListViewport(query model.ViewportQuery) []model.Place {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]model.Place, 0)
	for _, place := range s.places {
		exported := s.exportPlaceLocked(place)
		if query.CityCode != "" && exported.CityCode != query.CityCode {
			continue
		}
		if query.Category != "" && !strings.EqualFold(exported.Category, query.Category) {
			continue
		}
		if exported.Latitude < query.MinLat || exported.Latitude > query.MaxLat {
			continue
		}
		if exported.Longitude < query.MinLng || exported.Longitude > query.MaxLng {
			continue
		}
		if !matchesDecisionFilters(exported, query.PlaceDecisionFilters) {
			continue
		}
		items = append(items, exported)
	}

	sortPlaces(items, query.PlaceDecisionFilters)
	return items
}

func (s *Store) Search(query model.SearchQuery) ([]model.Place, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keyword := strings.ToLower(strings.TrimSpace(query.Query))
	filtered := make([]model.Place, 0)
	for _, place := range s.places {
		exported := s.exportPlaceLocked(place)
		if !isSearchablePlace(exported) {
			continue
		}
		if query.CityCode != "" && exported.CityCode != query.CityCode {
			continue
		}
		if query.Category != "" && !strings.EqualFold(exported.Category, query.Category) {
			continue
		}
		if keyword != "" {
			score, reason, highlights := searchPlaceMatch(exported, keyword)
			if score <= 0 {
				continue
			}
			exported.SearchScore = score
			exported.SearchReason = reason
			exported.SearchHighlights = highlights
		} else {
			exported.SearchReason = "当前推荐"
			exported.SearchHighlights = defaultSearchHighlights(exported)
		}
		if !matchesDecisionFilters(exported, query.PlaceDecisionFilters) {
			continue
		}
		filtered = append(filtered, exported)
	}

	if keyword != "" {
		sort.SliceStable(filtered, func(i, j int) bool {
			if filtered[i].SearchScore == filtered[j].SearchScore {
				return consensusScore(filtered[i]) > consensusScore(filtered[j])
			}
			return filtered[i].SearchScore > filtered[j].SearchScore
		})
	} else {
		sortPlaces(filtered, query.PlaceDecisionFilters)
	}

	total := len(filtered)
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []model.Place{}, total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total
}

func (s *Store) SearchInsight(query model.SearchQuery, items []model.Place, total int) model.SearchInsight {
	terms := compactTerms(expandSearchTerms(query.Query), 10)
	scope := inferSearchScope(query, terms)

	s.recordSearch(query, total)

	recent := s.recentSearchTerms(8)
	hot := s.hotSearchTerms(8)
	suggestions := s.searchSuggestions(query, terms, hot)
	didYouMean := didYouMean(query.Query)
	emptyHints := emptySearchHints(query, didYouMean, suggestions)

	insight := model.SearchInsight{
		Suggestions: suggestions,
		DidYouMean:  didYouMean,
		EmptyHints:  emptyHints,
		RecentTerms: recent,
		HotTerms:    hot,
		ParsedTerms: terms,
		SearchScope: scope,
	}

	if total == 0 {
		insight.FallbackPlaces = s.fallbackSearchPlaces(query, terms, 4)
	}

	return insight
}

func (s *Store) FindBySlugOrID(value string) (model.Place, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if place, ok := s.findPlaceLocked(value); ok {
		return s.exportPlaceLocked(place), true
	}
	return model.Place{}, false
}

func (s *Store) CheckArrival(userID int64, placeValue string, input ArrivalInput) (ArrivalResult, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return ArrivalResult{}, false
	}

	now := input.Timestamp
	if now.IsZero() {
		now = time.Now()
	}

	distance := haversineMeters(place.base.Latitude, place.base.Longitude, input.Latitude, input.Longitude)
	riskScore := 0.02
	arrivalType := "REMOTE"

	if strings.Contains(strings.ToLower(input.DeviceFingerprint), "risk") || input.Accuracy > 500 {
		arrivalType = "REJECTED"
		riskScore = 0.97
	} else if velocityAnomaly := s.hasVelocityAnomalyLocked(userID, input.Latitude, input.Longitude, now); velocityAnomaly {
		arrivalType = "REJECTED"
		riskScore = 0.88
	} else if distance <= 120 && input.Accuracy <= 120 {
		arrivalType = "ONSITE"
		riskScore = 0.03
	} else if distance <= 3000 {
		arrivalType = "REMOTE"
		riskScore = 0.12
	} else {
		arrivalType = "REJECTED"
		riskScore = 0.73
	}

	record := &arrivalRecord{
		ID:                s.nextArrivalID,
		UserID:            userID,
		PlaceID:           place.base.ID,
		ArrivalType:       arrivalType,
		DistanceMeters:    distance,
		RiskScore:         riskScore,
		DeviceFingerprint: input.DeviceFingerprint,
		Latitude:          input.Latitude,
		Longitude:         input.Longitude,
		CreatedAt:         now,
	}
	s.nextArrivalID++
	s.arrivals = append(s.arrivals, record)

	token := ""
	expiresIn := 0
	if arrivalType != "REJECTED" {
		token = "arr_" + strings.ReplaceAll(uuid.NewString(), "-", "")
		expiresIn = 900
		s.arrivalTokens[token] = &arrivalToken{
			Token:       token,
			UserID:      userID,
			PlaceID:     place.base.ID,
			ArrivalType: arrivalType,
			ExpiresAt:   now.Add(15 * time.Minute),
		}
	}

	s.incrementLordScoreLocked(place, userID, 1.4)
	s.recalculateCurrentLordLocked(place)
	s.refreshDecisionProfileLocked(place, now)

	return ArrivalResult{
		PlaceID:          place.base.ID,
		ArrivalType:      arrivalType,
		DistanceMeters:   round(distance, 1),
		RiskScore:        round(riskScore, 2),
		ArrivalToken:     token,
		ExpiresInSeconds: expiresIn,
	}, true
}

func (s *Store) CreateTag(userID int64, placeValue string, arrivalToken string, dimension string, tagName string) (TagResult, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return TagResult{}, "PLACE_NOT_FOUND", false
	}

	token, tokenStatus := s.validateArrivalTokenLocked(userID, place.base.ID, arrivalToken, true)
	if tokenStatus != "" {
		return TagResult{}, tokenStatus, false
	}
	if token.ArrivalType != "ONSITE" {
		return TagResult{}, "ARRIVAL_REQUIRED", false
	}

	for _, existing := range place.tags {
		if strings.EqualFold(existing.TagName, tagName) && strings.EqualFold(existing.Dimension, dimension) {
			return TagResult{}, "TAG_DUPLICATED", false
		}
	}

	s.nextTagID++
	tag := &tagState{
		ID:               s.nextTagID,
		PlaceID:          place.base.ID,
		CreatorID:        userID,
		Dimension:        strings.ToLower(strings.TrimSpace(dimension)),
		TagName:          strings.TrimSpace(tagName),
		Status:           "ACTIVE",
		SupportWeightSum: s.userWeightLocked(userID),
		ObjectWeightSum:  0,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	place.tags = append(place.tags, tag)
	s.incrementLordScoreLocked(place, userID, 3.2)
	s.recalculateCurrentLordLocked(place)
	s.refreshDecisionProfileLocked(place, tag.UpdatedAt)

	return TagResult{
		TagID:              tag.ID,
		Status:             tag.Status,
		SupportWeightSum:   round(tag.SupportWeightSum, 2),
		ObjectionWeightSum: round(tag.ObjectWeightSum, 2),
	}, "", true
}

func (s *Store) VoteTag(userID int64, placeValue string, tagID int64, arrivalToken string, action string) (TagResult, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return TagResult{}, "PLACE_NOT_FOUND", false
	}

	token, tokenStatus := s.validateArrivalTokenLocked(userID, place.base.ID, arrivalToken, false)
	if tokenStatus != "" {
		return TagResult{}, tokenStatus, false
	}
	if action == "OBJECT_TAG" && token.ArrivalType != "ONSITE" {
		return TagResult{}, "ARRIVAL_REQUIRED", false
	}

	tag := s.findTagLocked(place, tagID)
	if tag == nil {
		return TagResult{}, "PLACE_NOT_FOUND", false
	}

	weight := s.userWeightLocked(userID)
	if action == "SUPPORT_TAG" {
		tag.SupportWeightSum += weight
		s.incrementLordScoreLocked(place, userID, 1.6)
	} else {
		tag.ObjectWeightSum += weight
		s.incrementLordScoreLocked(place, userID, 0.8)
	}
	tag.UpdatedAt = time.Now()
	tag.Status = deriveTagStatus(tag.SupportWeightSum, tag.ObjectWeightSum)
	s.recalculateCurrentLordLocked(place)
	s.refreshDecisionProfileLocked(place, tag.UpdatedAt)

	return TagResult{
		TagID:       tag.ID,
		ActionType:  action,
		WeightValue: round(weight, 2),
		TagNetScore: round(tag.SupportWeightSum-tag.ObjectWeightSum, 2),
		TagStatus:   tag.Status,
	}, "", true
}

func (s *Store) CreateGuide(userID int64, placeValue string, arrivalToken string, guideText string) (GuideResult, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return GuideResult{}, "PLACE_NOT_FOUND", false
	}

	token, tokenStatus := s.validateArrivalTokenLocked(userID, place.base.ID, arrivalToken, true)
	if tokenStatus != "" {
		return GuideResult{}, tokenStatus, false
	}
	if token.ArrivalType != "ONSITE" {
		return GuideResult{}, "ARRIVAL_REQUIRED", false
	}

	s.nextGuideID++
	guide := &guideState{
		ID:               s.nextGuideID,
		PlaceID:          place.base.ID,
		CreatorID:        userID,
		Text:             strings.TrimSpace(guideText),
		Status:           "ACTIVE",
		SupportWeightSum: s.userWeightLocked(userID),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	place.guides = append(place.guides, guide)
	place.currentGuide = guide.ID
	s.incrementLordScoreLocked(place, userID, 4.1)
	s.recalculateCurrentLordLocked(place)
	s.refreshDecisionProfileLocked(place, guide.UpdatedAt)

	return GuideResult{
		GuideID:          guide.ID,
		Status:           guide.Status,
		SupportWeightSum: round(guide.SupportWeightSum, 2),
	}, "", true
}

func (s *Store) ConsensusSummary(userID int64, placeValue string) (ConsensusSummary, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return ConsensusSummary{}, false
	}

	lordUser := s.users[place.currentLord]
	if lordUser == nil {
		lordUser = &User{ID: place.currentLord, Nickname: place.base.CurrentLordName}
	}

	summary := ConsensusSummary{
		PlaceID: place.base.ID,
		CurrentLord: ConsensusLord{
			UserID:    lordUser.ID,
			Nickname:  lordUser.Nickname,
			LordScore: round(place.lordScores[lordUser.ID], 2),
		},
		CurrentGuide: ConsensusGuide{
			GuideID:   place.currentGuide,
			GuideText: s.currentGuideTextLocked(place),
		},
		Tags:              make([]ConsensusTag, 0, len(place.tags)),
		ChallengeEligible: s.userWeightLocked(userID) >= 1,
		UserWeight:        round(s.userWeightLocked(userID), 2),
		ArrivalContext:    s.latestArrivalTypeLocked(userID, place.base.ID),
		UpdatedAt:         time.Now(),
	}

	for _, tag := range place.tags {
		summary.Tags = append(summary.Tags, ConsensusTag{
			TagID:     tag.ID,
			Dimension: tag.Dimension,
			TagName:   tag.TagName,
			Status:    tag.Status,
			NetScore:  round(tag.SupportWeightSum-tag.ObjectWeightSum, 2),
		})
	}

	sort.Slice(summary.Tags, func(i, j int) bool {
		return summary.Tags[i].NetScore > summary.Tags[j].NetScore
	})

	return summary, true
}

func (s *Store) ChallengeLord(userID int64, placeValue string, arrivalToken string) (ChallengeResult, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return ChallengeResult{}, "PLACE_NOT_FOUND", false
	}

	token, tokenStatus := s.validateArrivalTokenLocked(userID, place.base.ID, arrivalToken, true)
	if tokenStatus != "" {
		return ChallengeResult{}, tokenStatus, false
	}
	if token.ArrivalType != "ONSITE" {
		return ChallengeResult{}, "ARRIVAL_REQUIRED", false
	}

	currentLordID := place.currentLord
	currentScore := place.lordScores[currentLordID]
	challengerScore := place.lordScores[userID] + 2.2
	replaceThreshold := math.Max(currentScore+1.5, currentScore*1.02)
	replaced := challengerScore >= replaceThreshold
	if replaced {
		place.lordScores[userID] = challengerScore
		place.currentLord = userID
	}
	s.refreshDecisionProfileLocked(place, time.Now())

	return ChallengeResult{
		PlaceID:          place.base.ID,
		CurrentLordID:    currentLordID,
		ChallengerID:     userID,
		CurrentLordScore: round(currentScore, 2),
		ChallengerScore:  round(challengerScore, 2),
		ReplaceThreshold: round(replaceThreshold, 2),
		Replaced:         replaced,
	}, "", true
}

func (s *Store) ProfileSummary(userID int64) ProfileSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.profileSummaryLocked(userID)
}

func (s *Store) profileSummaryLocked(userID int64) ProfileSummary {
	user := s.ensureUserLocked(userID)
	summary := ProfileSummary{
		UserID:          user.ID,
		Nickname:        user.Nickname,
		AvatarURL:       user.AvatarURL,
		Bio:             user.Bio,
		PreferredLang:   user.PreferredLanguage,
		CityCode:        user.CityCode,
		SavedCount:      len(s.savedPlaces[userID]),
		SavedPlaceCount: len(s.savedPlaces[userID]),
		UserWeight:      round(s.userWeightLocked(userID), 2),
	}

	for _, arrival := range s.arrivals {
		if arrival.UserID == userID {
			summary.ArrivalCount++
		}
	}

	for _, place := range s.places {
		if place.currentLord == userID {
			summary.LordCount++
		}
		for _, tag := range place.tags {
			if tag.CreatorID == userID {
				summary.TagCount++
			}
		}
	}

	return summary
}

func (s *Store) UpdateUserPreferences(userID int64, preferredLanguage string) ProfileSummary {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := s.ensureUserLocked(userID)
	normalized := strings.TrimSpace(preferredLanguage)
	if normalized != "" {
		user.PreferredLanguage = normalized
	}

	return s.profileSummaryLocked(userID)
}

func (s *Store) ProfileArrivals(userID int64) []ProfileArrivalItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]ProfileArrivalItem, 0)
	for i := len(s.arrivals) - 1; i >= 0; i-- {
		arrival := s.arrivals[i]
		if arrival.UserID != userID {
			continue
		}
		place := s.places[arrival.PlaceID]
		items = append(items, ProfileArrivalItem{
			ArrivalID:      arrival.ID,
			PlaceID:        arrival.PlaceID,
			PlaceName:      place.base.Name,
			ArrivalType:    arrival.ArrivalType,
			DistanceMeters: round(arrival.DistanceMeters, 1),
			CreatedAt:      arrival.CreatedAt,
		})
	}
	return items
}

func (s *Store) ProfileLords(userID int64) []ProfileLordItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]ProfileLordItem, 0)
	for _, place := range s.places {
		if place.currentLord != userID {
			continue
		}
		items = append(items, ProfileLordItem{
			PlaceID:       place.base.ID,
			PlaceName:     place.base.Name,
			LordScore:     round(place.lordScores[userID], 2),
			CurrentStatus: "CURRENT_LORD",
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].LordScore > items[j].LordScore
	})
	return items
}

func (s *Store) SavedPlaces(userID int64) []SavedPlaceItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]SavedPlaceItem, 0)
	for _, placeID := range s.savedPlaces[userID] {
		place := s.places[placeID]
		if place == nil {
			continue
		}
		exported := s.exportPlaceLocked(place)
		items = append(items, SavedPlaceItem{
			PlaceID:   exported.ID,
			PlaceName: exported.Name,
			Category:  exported.Category,
			District:  exported.District,
			ImageURL:  exported.ImageURL,
		})
	}
	return items
}

func (s *Store) IsPlaceSaved(userID int64, placeValue string) (SavedPlaceState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return SavedPlaceState{}, false
	}

	return SavedPlaceState{
		PlaceID: place.base.ID,
		Saved:   containsPlaceID(s.savedPlaces[userID], place.base.ID),
	}, true
}

func (s *Store) SavePlace(userID int64, placeValue string) (SavedPlaceState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return SavedPlaceState{}, false
	}

	if !containsPlaceID(s.savedPlaces[userID], place.base.ID) {
		s.savedPlaces[userID] = append(s.savedPlaces[userID], place.base.ID)
	}

	return SavedPlaceState{
		PlaceID: place.base.ID,
		Saved:   true,
	}, true
}

func (s *Store) UnsavePlace(userID int64, placeValue string) (SavedPlaceState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	place, ok := s.findPlaceLocked(placeValue)
	if !ok {
		return SavedPlaceState{}, false
	}

	next := make([]int64, 0, len(s.savedPlaces[userID]))
	for _, placeID := range s.savedPlaces[userID] {
		if placeID != place.base.ID {
			next = append(next, placeID)
		}
	}
	s.savedPlaces[userID] = next

	return SavedPlaceState{
		PlaceID: place.base.ID,
		Saved:   false,
	}, true
}

func (s *Store) AdminOverview() AdminOverview {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tagsCount int
	var guidesCount int
	for _, place := range s.places {
		tagsCount += len(place.tags)
		guidesCount += len(place.guides)
	}

	return AdminOverview{
		UsersCount:        len(s.users),
		PlacesCount:       len(s.places),
		ArrivalsCount:     len(s.arrivals),
		TagsCount:         tagsCount,
		GuidesCount:       guidesCount,
		ActiveTokensCount: len(s.arrivalTokens),
	}
}

func (s *Store) AdminRiskRecords(limit int) []AdminRiskRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 20
	}

	items := make([]AdminRiskRecord, 0, limit)
	for i := len(s.arrivals) - 1; i >= 0; i-- {
		arrival := s.arrivals[i]
		if arrival.RiskScore < 0.5 && arrival.ArrivalType != "REJECTED" {
			continue
		}

		placeName := ""
		if place := s.places[arrival.PlaceID]; place != nil {
			placeName = place.base.Name
		}

		items = append(items, AdminRiskRecord{
			ArrivalID:         arrival.ID,
			UserID:            arrival.UserID,
			PlaceID:           arrival.PlaceID,
			PlaceName:         placeName,
			ArrivalType:       arrival.ArrivalType,
			RiskScore:         round(arrival.RiskScore, 2),
			DeviceFingerprint: arrival.DeviceFingerprint,
			CreatedAt:         arrival.CreatedAt,
		})

		if len(items) >= limit {
			break
		}
	}

	return items
}

func (s *Store) AdminRecentActivities(limit int) []AdminActivityRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 20
	}

	items := make([]AdminActivityRecord, 0, limit)
	for _, place := range s.places {
		for _, tag := range place.tags {
			items = append(items, AdminActivityRecord{
				Kind:      "TAG",
				PlaceID:   place.base.ID,
				PlaceName: place.base.Name,
				ActorID:   tag.CreatorID,
				Summary:   tag.TagName + " · " + tag.Status,
				CreatedAt: time.Now(),
			})
		}
		for _, guide := range place.guides {
			items = append(items, AdminActivityRecord{
				Kind:      "GUIDE",
				PlaceID:   place.base.ID,
				PlaceName: place.base.Name,
				ActorID:   guide.CreatorID,
				Summary:   guide.Text,
				CreatedAt: time.Now(),
			})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})

	if len(items) > limit {
		items = items[:limit]
	}
	return items
}

func (s *Store) AdminReviewRecords(limit int) []AdminReviewRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 20
	}

	items := make([]AdminReviewRecord, 0, limit)
	for _, place := range s.places {
		profile := place.profile
		if profile.ReviewStatus == "" || profile.ReviewStatus == "CLEAR" {
			continue
		}
		items = append(items, AdminReviewRecord{
			PlaceID:      place.base.ID,
			PlaceName:    place.base.Name,
			ReviewStatus: profile.ReviewStatus,
			ReviewFlags:  profile.ReviewFlags,
			Confidence:   round(profile.Confidence, 2),
			UpdatedAt:    profile.UpdatedAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})

	if len(items) > limit {
		items = items[:limit]
	}
	return items
}

func (s *Store) ensureUserLocked(userID int64) *User {
	user, ok := s.users[userID]
	if ok {
		return user
	}
	user = &User{
		ID:                userID,
		Nickname:          "用户" + strconv.FormatInt(userID, 10),
		Bio:               "新加入的城市探索者",
		PreferredLanguage: "zh-CN",
		CityCode:          "shanghai",
	}
	s.users[userID] = user
	return user
}

func (s *Store) validateArrivalTokenLocked(userID int64, placeID int64, tokenValue string, requireToken bool) (*arrivalToken, string) {
	tokenValue = strings.TrimSpace(tokenValue)
	if tokenValue == "" {
		if requireToken {
			return nil, "ARRIVAL_REQUIRED"
		}
		return nil, "ARRIVAL_REQUIRED"
	}

	token, ok := s.arrivalTokens[tokenValue]
	if !ok {
		return nil, "ARRIVAL_TOKEN_EXPIRED"
	}
	if token.UserID != userID || token.PlaceID != placeID {
		return nil, "FORBIDDEN_ACTION"
	}
	if time.Now().After(token.ExpiresAt) {
		delete(s.arrivalTokens, tokenValue)
		return nil, "ARRIVAL_TOKEN_EXPIRED"
	}
	return token, ""
}

func (s *Store) hasVelocityAnomalyLocked(userID int64, lat float64, lng float64, now time.Time) bool {
	for i := len(s.arrivals) - 1; i >= 0; i-- {
		arrival := s.arrivals[i]
		if arrival.UserID != userID {
			continue
		}
		duration := now.Sub(arrival.CreatedAt).Seconds()
		if duration <= 0 || duration > 900 {
			return false
		}
		distance := haversineMeters(arrival.Latitude, arrival.Longitude, lat, lng)
		return distance/duration > 80
	}
	return false
}

func (s *Store) latestArrivalTypeLocked(userID int64, placeID int64) string {
	for i := len(s.arrivals) - 1; i >= 0; i-- {
		arrival := s.arrivals[i]
		if arrival.UserID == userID && arrival.PlaceID == placeID {
			return arrival.ArrivalType
		}
	}
	return "UNKNOWN"
}

func (s *Store) userWeightLocked(userID int64) float64 {
	weight := 1.0
	for _, arrival := range s.arrivals {
		if arrival.UserID == userID && arrival.ArrivalType == "ONSITE" {
			weight += 0.12
		}
	}
	for _, place := range s.places {
		for _, tag := range place.tags {
			if tag.CreatorID == userID {
				weight += 0.18
			}
		}
		for _, guide := range place.guides {
			if guide.CreatorID == userID {
				weight += 0.24
			}
		}
	}
	return weight
}

func (s *Store) incrementLordScoreLocked(place *placeState, userID int64, delta float64) {
	s.ensureUserLocked(userID)
	place.lordScores[userID] += delta
}

func (s *Store) recalculateCurrentLordLocked(place *placeState) {
	var topUserID int64
	var topScore float64
	for userID, score := range place.lordScores {
		if score > topScore {
			topUserID = userID
			topScore = score
		}
	}
	if topUserID != 0 {
		place.currentLord = topUserID
	}
}

func (s *Store) currentGuideTextLocked(place *placeState) string {
	for _, guide := range place.guides {
		if guide.ID == place.currentGuide {
			return guide.Text
		}
	}
	if len(place.guides) > 0 {
		return place.guides[len(place.guides)-1].Text
	}
	return ""
}

func (s *Store) findTagLocked(place *placeState, tagID int64) *tagState {
	for _, tag := range place.tags {
		if tag.ID == tagID {
			return tag
		}
	}
	return nil
}

func (s *Store) findPlaceLocked(value string) (*placeState, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, false
	}
	if place, ok := s.placesBySlug[value]; ok {
		return place, true
	}
	if id, err := strconv.ParseInt(value, 10, 64); err == nil {
		place, ok := s.places[id]
		return place, ok
	}
	return nil, false
}

func (s *Store) exportPlaceLocked(place *placeState) model.Place {
	exported := place.base
	exported.CurrentLordID = place.currentLord
	if user, ok := s.users[place.currentLord]; ok {
		exported.CurrentLordName = user.Nickname
	}
	exported.CurrentGuideText = s.currentGuideTextLocked(place)

	tags := make([]model.TagSummary, 0, len(place.tags))
	for _, tag := range place.tags {
		tags = append(tags, model.TagSummary{Title: tag.TagName})
	}
	sort.Slice(tags, func(i, j int) bool {
		return tags[i].Title < tags[j].Title
	})
	if len(tags) > 3 {
		tags = tags[:3]
	}
	exported.TopTags = tags
	exported.DecisionProfile = place.profile
	return exported
}

func deriveTagStatus(support float64, object float64) string {
	net := support - object
	switch {
	case net >= 8:
		return "REINFORCED"
	case object > support*0.75:
		return "CONTESTED"
	default:
		return "ACTIVE"
	}
}

func dimensionByIndex(index int) string {
	switch index {
	case 0:
		return "scene"
	case 1:
		return "thing"
	default:
		return "people"
	}
}

func tagTitles(tags []model.TagSummary) string {
	items := make([]string, 0, len(tags))
	for _, tag := range tags {
		items = append(items, tag.Title)
	}
	return strings.Join(items, " ")
}

func isSearchablePlace(place model.Place) bool {
	if !strings.EqualFold(place.Status, "ACTIVE") && !strings.EqualFold(place.Status, "OPEN") {
		return false
	}
	if containsString(place.DecisionProfile.ReviewFlags, "SAFETY_REVIEW") {
		return false
	}
	return true
}

type searchAliasRule struct {
	Key        string
	Terms      []string
	Suggestion string
	Kind       string
	Reason     string
}

func searchAliasRules() []searchAliasRule {
	return []searchAliasRule{
		{Key: "coffee", Terms: []string{"咖啡", "cafe", "手冲"}, Suggestion: "咖啡", Kind: "intent", Reason: "英文同义词"},
		{Key: "cafe", Terms: []string{"咖啡", "coffee", "手冲"}, Suggestion: "咖啡", Kind: "intent", Reason: "英文同义词"},
		{Key: "coffe", Terms: []string{"coffee", "咖啡"}, Suggestion: "coffee", Kind: "correction", Reason: "拼写纠错"},
		{Key: "kafei", Terms: []string{"咖啡", "coffee", "cafe"}, Suggestion: "咖啡", Kind: "pinyin", Reason: "拼音匹配"},
		{Key: "quiet", Terms: []string{"安静", "独处", "solo", "quiet"}, Suggestion: "安静", Kind: "scene", Reason: "英文同义词"},
		{Key: "solo", Terms: []string{"独处", "一个人", "安静"}, Suggestion: "适合一个人", Kind: "intent", Reason: "意图识别"},
		{Key: "photo", Terms: []string{"拍照", "出片", "机位", "逆光", "shoot"}, Suggestion: "适合拍照", Kind: "intent", Reason: "英文同义词"},
		{Key: "shoot", Terms: []string{"拍照", "出片", "机位", "photo"}, Suggestion: "适合拍照", Kind: "intent", Reason: "英文同义词"},
		{Key: "free", Terms: []string{"免费", "无消费", "budget:free"}, Suggestion: "免费", Kind: "budget", Reason: "预算识别"},
		{Key: "cheap", Terms: []string{"低预算", "便宜", "low"}, Suggestion: "低预算", Kind: "budget", Reason: "预算识别"},
		{Key: "walk", Terms: []string{"步行", "附近", "walk"}, Suggestion: "步行可达", Kind: "access", Reason: "可达性识别"},
		{Key: "nearby", Terms: []string{"附近", "近", "nearby"}, Suggestion: "附近", Kind: "access", Reason: "可达性识别"},
		{Key: "open", Terms: []string{"营业", "现在", "open"}, Suggestion: "当前开放", Kind: "access", Reason: "状态识别"},
		{Key: "wifi", Terms: []string{"wi-fi", "wifi", "无线网络"}, Suggestion: "Wi-Fi", Kind: "facility", Reason: "设施识别"},
		{Key: "outlet", Terms: []string{"插座", "充电", "plug"}, Suggestion: "插座", Kind: "facility", Reason: "设施识别"},
		{Key: "plug", Terms: []string{"插座", "充电", "outlet"}, Suggestion: "插座", Kind: "facility", Reason: "设施识别"},
		{Key: "no reservation", Terms: []string{"无需预约", "不用预约", "no-reservation"}, Suggestion: "无需预约", Kind: "access", Reason: "规则识别"},
		{Key: "queue", Terms: []string{"排队", "拥挤", "no-queue"}, Suggestion: "少排队", Kind: "scene", Reason: "场景识别"},
		{Key: "late night", Terms: []string{"夜里", "夜宵", "深夜"}, Suggestion: "深夜可去", Kind: "time", Reason: "时段识别"},
		{Key: "foreigner", Terms: []string{"外籍友好", "外国人", "english", "en", "foreign-friendly", "language-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "foreign", Terms: []string{"外籍友好", "外国人", "english", "en", "foreign-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "expat", Terms: []string{"外籍友好", "外国人", "english", "en", "foreign-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "english", Terms: []string{"英文", "英语", "en", "language-friendly", "foreign-friendly"}, Suggestion: "英文友好", Kind: "language", Reason: "语言识别"},
		{Key: "japanese", Terms: []string{"日文", "日语", "ja", "language-friendly"}, Suggestion: "日语友好", Kind: "language", Reason: "语言识别"},
		{Key: "korean", Terms: []string{"韩文", "韩语", "ko", "language-friendly"}, Suggestion: "韩语友好", Kind: "language", Reason: "语言识别"},
		{Key: "jingan", Terms: []string{"静安", "jing an"}, Suggestion: "静安", Kind: "district", Reason: "拼音匹配"},
		{Key: "xuhui", Terms: []string{"徐汇", "xu hui"}, Suggestion: "徐汇", Kind: "district", Reason: "拼音匹配"},
		{Key: "putuo", Terms: []string{"普陀", "pu tuo"}, Suggestion: "普陀", Kind: "district", Reason: "拼音匹配"},
		{Key: "qiaoxia", Terms: []string{"桥下", "桥下咖啡", "咖啡"}, Suggestion: "桥下咖啡", Kind: "place", Reason: "拼音匹配"},
		{Key: "changqiao", Terms: []string{"长桥", "长桥夜面", "夜面"}, Suggestion: "长桥夜面", Kind: "place", Reason: "拼音匹配"},
		{Key: "yemian", Terms: []string{"夜面", "长桥夜面", "夜宵"}, Suggestion: "长桥夜面", Kind: "place", Reason: "拼音匹配"},
		{Key: "jiuchang", Terms: []string{"旧厂", "旧厂周末市集", "市集"}, Suggestion: "旧厂周末市集", Kind: "place", Reason: "拼音匹配"},
		{Key: "shiji", Terms: []string{"市集", "周末市集"}, Suggestion: "市集", Kind: "category", Reason: "拼音匹配"},
		{Key: "tiantai", Terms: []string{"天台", "天台机位", "拍照"}, Suggestion: "天台机位", Kind: "place", Reason: "拼音匹配"},
		{Key: "suhewan", Terms: []string{"苏河湾", "苏河湾台阶", "台阶"}, Suggestion: "苏河湾台阶", Kind: "place", Reason: "拼音匹配"},
		{Key: "外籍", Terms: []string{"外籍友好", "外国人", "english", "en", "foreign-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "外国人", Terms: []string{"外籍友好", "english", "en", "foreign-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "外籍友好", Terms: []string{"外国人", "english", "en", "foreign-friendly"}, Suggestion: "外籍友好", Kind: "audience", Reason: "人群识别"},
		{Key: "英文", Terms: []string{"英语", "english", "en", "language-friendly"}, Suggestion: "英文友好", Kind: "language", Reason: "语言识别"},
		{Key: "英语", Terms: []string{"英文", "english", "en", "language-friendly"}, Suggestion: "英文友好", Kind: "language", Reason: "语言识别"},
		{Key: "日语", Terms: []string{"日文", "japanese", "ja", "language-friendly"}, Suggestion: "日语友好", Kind: "language", Reason: "语言识别"},
		{Key: "韩语", Terms: []string{"韩文", "korean", "ko", "language-friendly"}, Suggestion: "韩语友好", Kind: "language", Reason: "语言识别"},
		{Key: "久坐", Terms: []string{"可久坐", "不催人", "stay", "long-stay"}, Suggestion: "适合久坐", Kind: "intent", Reason: "意图识别"},
		{Key: "拍照", Terms: []string{"出片", "机位", "photo", "shoot"}, Suggestion: "适合拍照", Kind: "intent", Reason: "意图识别"},
		{Key: "安静", Terms: []string{"独处", "quiet", "solo"}, Suggestion: "安静", Kind: "scene", Reason: "场景识别"},
		{Key: "免费", Terms: []string{"无消费", "free", "budget:free"}, Suggestion: "免费", Kind: "budget", Reason: "预算识别"},
	}
}

func searchPlaceMatch(place model.Place, rawQuery string) (float64, string, []string) {
	terms := expandSearchTerms(rawQuery)
	if len(terms) == 0 {
		return 0, "", nil
	}

	fields := []struct {
		name   string
		text   string
		score  float64
		reason string
	}{
		{"place_name", place.Name, 120, "地点名匹配"},
		{"district", place.District, 70, "片区匹配"},
		{"address", place.AddressText, 58, "地址匹配"},
		{"category", place.Category + " " + place.Subcategory, 46, "品类匹配"},
		{"business", place.BusinessContent, 54, "经营内容匹配"},
		{"signature", strings.Join(place.SignatureItems, " "), 60, "招牌内容匹配"},
		{"menu", menuItemText(place.MenuItems), 52, "菜单匹配"},
		{"facilities", strings.Join(place.Facilities, " "), 56, "设施匹配"},
		{"language", strings.Join(place.LanguageSupport, " ") + " " + strings.Join(place.PaymentOptions, " "), 68, "支持外语/外籍友好"},
		{"guide", place.CurrentGuideText + " " + place.ListNote, 62, "指南里提到"},
		{"tags", tagTitles(place.TopTags), 76, "真实标签匹配"},
		{"profile", profileSearchText(place), 84, "符合地点画像"},
	}

	var score float64
	reason := ""
	highlights := make([]string, 0, 5)
	for _, term := range terms {
		for _, field := range fields {
			if field.text == "" {
				continue
			}
			if strings.Contains(normalizeSearchText(field.text), term) {
				score += field.score
				if reason == "" || field.score > 70 {
					reason = field.reason
				}
				highlights = appendUnique(highlights, highlightForField(field.name, term, place)...)
			}
		}
	}

	if score <= 0 {
		return 0, "", nil
	}
	score += consensusScore(place) * 0.18
	score += freshnessScore(place) * 0.8
	score += geoSearchBonus(place)
	score -= disputeScore(place) * 1.2
	if reason == "" {
		reason = "相关地点"
	}
	highlights = appendUnique(highlights, defaultSearchHighlights(place)...)
	if len(highlights) > 4 {
		highlights = highlights[:4]
	}
	return score, reason, highlights
}

func expandSearchTerms(rawQuery string) []string {
	normalized := normalizeSearchText(rawQuery)
	if normalized == "" {
		return nil
	}

	terms := []string{normalized}
	compact := strings.ReplaceAll(normalized, " ", "")
	if compact != normalized {
		terms = appendUnique(terms, compact)
	}
	for _, part := range strings.Fields(normalized) {
		terms = appendUnique(terms, part)
	}

	for _, term := range append([]string{}, terms...) {
		for _, rule := range searchAliasRules() {
			if strings.Contains(term, normalizeSearchText(rule.Key)) {
				for _, value := range rule.Terms {
					terms = appendUnique(terms, normalizeSearchText(value))
				}
			}
		}
	}
	return terms
}

func geoSearchBonus(place model.Place) float64 {
	switch {
	case place.DistanceKilometers <= 0.8:
		return 10
	case place.DistanceKilometers <= 1.5:
		return 6
	case place.DistanceKilometers <= 3:
		return 2
	default:
		return 0
	}
}

func profileSearchText(place model.Place) string {
	profile := place.DecisionProfile
	return strings.Join([]string{
		strings.Join(profile.IntentTags, " "),
		strings.Join(profile.AccessTags, " "),
		strings.Join(profile.SceneTags, " "),
		profile.BudgetLevel,
		"budget:" + profile.BudgetLevel,
		strings.Join(profile.AudienceTags, " "),
	}, " ")
}

func normalizeSearchText(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer("　", " ", ",", " ", "，", " ", "。", " ", ".", " ", "/", " ", "、", " ", "#", "")
	return strings.Join(strings.Fields(replacer.Replace(value)), " ")
}

func highlightForField(field string, term string, place model.Place) []string {
	switch field {
	case "language":
		return []string{"外籍友好"}
	case "profile":
		for _, tag := range place.DecisionProfile.AudienceTags {
			if strings.Contains(tag, term) || strings.Contains(term, tag) {
				return []string{tag}
			}
		}
		if place.DecisionProfile.BudgetLevel != "" && strings.Contains(term, place.DecisionProfile.BudgetLevel) {
			return []string{place.DecisionProfile.BudgetLevel}
		}
		return appendUnique(place.DecisionProfile.IntentTags, place.DecisionProfile.SceneTags...)
	case "tags":
		return tagTitleValues(place.TopTags)
	case "facilities":
		return place.Facilities
	case "signature":
		return place.SignatureItems
	default:
		return defaultSearchHighlights(place)
	}
}

func defaultSearchHighlights(place model.Place) []string {
	highlights := make([]string, 0, 4)
	highlights = appendUnique(highlights, place.DecisionProfile.AudienceTags...)
	highlights = appendUnique(highlights, place.DecisionProfile.IntentTags...)
	highlights = appendUnique(highlights, place.DecisionProfile.SceneTags...)
	if place.DecisionProfile.BudgetLevel != "" {
		highlights = appendUnique(highlights, place.DecisionProfile.BudgetLevel)
	}
	if len(highlights) == 0 {
		highlights = appendUnique(highlights, tagTitleValues(place.TopTags)...)
	}
	if len(highlights) > 4 {
		return highlights[:4]
	}
	return highlights
}

func tagTitleValues(tags []model.TagSummary) []string {
	values := make([]string, 0, len(tags))
	for _, tag := range tags {
		values = append(values, tag.Title)
	}
	return values
}

func compactTerms(items []string, limit int) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		result = appendUnique(result, item)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

func inferSearchScope(query model.SearchQuery, terms []string) string {
	if query.Category != "" {
		return "category"
	}
	if query.Audience != "" {
		return "audience"
	}
	if query.Intent != "" || query.Scene != "" {
		return "intent"
	}
	for _, term := range terms {
		switch {
		case containsAny(term, "外籍", "foreign", "english", "language"):
			return "audience"
		case containsAny(term, "静安", "徐汇", "普陀", "jingan", "xuhui", "putuo"):
			return "district"
		case containsAny(term, "安静", "久坐", "拍照", "免费", "open", "quiet", "photo", "free"):
			return "intent"
		}
	}
	return "place"
}

func (s *Store) recordSearch(query model.SearchQuery, total int) {
	suggestions := searchSuggestionsFromQuery(query)
	if len(suggestions) == 0 {
		return
	}

	s.searchMu.Lock()
	defer s.searchMu.Unlock()

	now := time.Now()
	for _, suggestion := range suggestions {
		key := normalizeSearchText(suggestion.Value)
		if key == "" {
			continue
		}
		stat := s.searchTerms[key]
		if stat == nil {
			stat = &searchTermState{
				Label: suggestion.Label,
				Value: suggestion.Value,
				Kind:  suggestion.Kind,
			}
			s.searchTerms[key] = stat
		}
		stat.Count++
		stat.LastSeen = now
		stat.LastTotal = total
		s.recentSearches = prependRecentSearch(s.recentSearches, suggestion, 20)
	}
}

func searchSuggestionsFromQuery(query model.SearchQuery) []model.SearchSuggestion {
	items := make([]model.SearchSuggestion, 0, 4)
	raw := strings.TrimSpace(query.Query)
	if raw != "" {
		label := raw
		if correction := didYouMean(raw); correction != "" {
			label = correction
		}
		items = append(items, model.SearchSuggestion{
			Label:  label,
			Value:  raw,
			Kind:   "query",
			Reason: "用户搜索",
		})
	}
	filterSuggestions := []model.SearchSuggestion{
		filterSuggestion(query.Audience, "audience"),
		filterSuggestion(query.Access, "access"),
		filterSuggestion(query.Intent, "intent"),
		filterSuggestion(query.Scene, "scene"),
		filterSuggestion(query.Budget, "budget"),
		filterSuggestion(query.Category, "category"),
	}
	for _, item := range filterSuggestions {
		if item.Value != "" {
			items = append(items, item)
		}
	}
	return items
}

func filterSuggestion(value string, kind string) model.SearchSuggestion {
	if value == "" || value == "all" {
		return model.SearchSuggestion{}
	}
	labels := map[string]string{
		"foreign-friendly":  "外籍友好",
		"language-friendly": "语言友好",
		"new-user-friendly": "新手友好",
		"open":              "当前开放",
		"no-reservation":    "无需预约",
		"walk":              "步行可达",
		"nearby":            "附近",
		"photo":             "适合拍照",
		"stay":              "适合久坐",
		"quiet":             "安静",
		"free":              "免费",
		"low":               "低预算",
		"mid":               "中等预算",
		"high":              "高预算",
		"EAT":               "吃",
		"PLAY":              "玩",
		"SHOOT":             "拍",
		"REST":              "躺",
	}
	label := labels[value]
	if label == "" {
		label = value
	}
	return model.SearchSuggestion{
		Label:  label,
		Value:  value,
		Kind:   kind,
		Reason: "筛选条件",
	}
}

func prependRecentSearch(items []model.SearchSuggestion, next model.SearchSuggestion, limit int) []model.SearchSuggestion {
	result := []model.SearchSuggestion{next}
	nextKey := normalizeSearchText(next.Value)
	for _, item := range items {
		if normalizeSearchText(item.Value) == nextKey {
			continue
		}
		result = append(result, item)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

func (s *Store) recentSearchTerms(limit int) []model.SearchSuggestion {
	s.searchMu.Lock()
	defer s.searchMu.Unlock()

	if len(s.recentSearches) == 0 {
		return defaultSearchSuggestions(limit)
	}
	items := append([]model.SearchSuggestion{}, s.recentSearches...)
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func (s *Store) hotSearchTerms(limit int) []model.SearchSuggestion {
	s.searchMu.Lock()
	defer s.searchMu.Unlock()

	if len(s.searchTerms) == 0 {
		return defaultSearchSuggestions(limit)
	}
	items := make([]model.SearchSuggestion, 0, len(s.searchTerms))
	for _, stat := range s.searchTerms {
		items = append(items, model.SearchSuggestion{
			Label:  stat.Label,
			Value:  stat.Value,
			Kind:   stat.Kind,
			Reason: "搜索热词",
			Count:  stat.Count,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return normalizeSearchText(items[i].Label) < normalizeSearchText(items[j].Label)
		}
		return items[i].Count > items[j].Count
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func (s *Store) searchSuggestions(query model.SearchQuery, terms []string, hot []model.SearchSuggestion) []model.SearchSuggestion {
	suggestions := make([]model.SearchSuggestion, 0, 10)
	normalized := normalizeSearchText(query.Query)
	if normalized == "" {
		base := appendUniqueSuggestions(defaultSearchSuggestions(8), hot...)
		if len(base) > 8 {
			return base[:8]
		}
		return base
	}

	for _, rule := range searchAliasRules() {
		key := normalizeSearchText(rule.Key)
		if strings.Contains(normalized, key) || strings.Contains(strings.ReplaceAll(normalized, " ", ""), key) {
			value := rule.Suggestion
			if value == "" {
				value = rule.Terms[0]
			}
			suggestions = appendUniqueSuggestions(suggestions, model.SearchSuggestion{
				Label:  value,
				Value:  value,
				Kind:   rule.Kind,
				Reason: rule.Reason,
			})
		}
	}

	for _, term := range terms {
		if term == normalized {
			continue
		}
		label := term
		if strings.HasPrefix(term, "budget:") {
			label = strings.TrimPrefix(term, "budget:")
		}
		suggestions = appendUniqueSuggestions(suggestions, model.SearchSuggestion{
			Label:  label,
			Value:  label,
			Kind:   "related",
			Reason: "相关词",
		})
	}

	for _, item := range hot {
		if strings.Contains(normalizeSearchText(item.Label), normalized) || strings.Contains(normalizeSearchText(item.Value), normalized) {
			suggestions = appendUniqueSuggestions(suggestions, item)
		}
	}

	suggestions = appendUniqueSuggestions(suggestions, s.placeNameSuggestions(normalized, 4)...)
	if len(suggestions) == 0 {
		suggestions = defaultSearchSuggestions(6)
	}
	if len(suggestions) > 8 {
		suggestions = suggestions[:8]
	}
	return suggestions
}

func (s *Store) placeNameSuggestions(query string, limit int) []model.SearchSuggestion {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]model.SearchSuggestion, 0, limit)
	for _, place := range s.places {
		exported := s.exportPlaceLocked(place)
		if !isSearchablePlace(exported) {
			continue
		}
		pool := normalizeSearchText(strings.Join([]string{
			exported.Name,
			exported.District,
			exported.Subcategory,
			tagTitles(exported.TopTags),
			profileSearchText(exported),
		}, " "))
		if query == "" || strings.Contains(pool, query) {
			items = appendUniqueSuggestions(items, model.SearchSuggestion{
				Label:  exported.Name,
				Value:  exported.Name,
				Kind:   "place",
				Reason: exported.District,
			})
		}
		if len(items) >= limit {
			break
		}
	}
	return items
}

func didYouMean(rawQuery string) string {
	normalized := normalizeSearchText(rawQuery)
	compact := strings.ReplaceAll(normalized, " ", "")
	if normalized == "" {
		return ""
	}
	for _, rule := range searchAliasRules() {
		key := normalizeSearchText(rule.Key)
		if normalized == key || compact == key {
			if rule.Suggestion != "" && normalizeSearchText(rule.Suggestion) != normalized {
				return rule.Suggestion
			}
		}
	}
	corrections := map[string]string{
		"cofee":    "coffee",
		"coffe":    "coffee",
		"jingan":   "静安",
		"jing an":  "静安",
		"qiaoxia":  "桥下咖啡",
		"qiao xia": "桥下咖啡",
		"tiantai":  "天台机位",
		"suhe":     "苏河湾台阶",
	}
	if value := corrections[normalized]; value != "" {
		return value
	}
	if value := corrections[compact]; value != "" {
		return value
	}
	return ""
}

func emptySearchHints(query model.SearchQuery, didYouMean string, suggestions []model.SearchSuggestion) []model.SearchSuggestion {
	hints := make([]model.SearchSuggestion, 0, 6)
	if didYouMean != "" {
		hints = appendUniqueSuggestions(hints, model.SearchSuggestion{
			Label:  didYouMean,
			Value:  didYouMean,
			Kind:   "correction",
			Reason: "换个写法试试",
		})
	}
	hints = appendUniqueSuggestions(hints, suggestions...)
	hints = appendUniqueSuggestions(hints, defaultSearchSuggestions(6)...)
	if len(hints) > 6 {
		hints = hints[:6]
	}
	return hints
}

func (s *Store) fallbackSearchPlaces(query model.SearchQuery, terms []string, limit int) []model.Place {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]model.Place, 0, len(s.places))
	for _, place := range s.places {
		exported := s.exportPlaceLocked(place)
		if !isSearchablePlace(exported) {
			continue
		}
		if query.CityCode != "" && exported.CityCode != query.CityCode {
			continue
		}
		if query.Category != "" && !strings.EqualFold(exported.Category, query.Category) {
			continue
		}
		if !matchesDecisionFilters(exported, query.PlaceDecisionFilters) {
			continue
		}
		exported.SearchReason = "没有精确命中，推荐相近地点"
		exported.SearchHighlights = defaultSearchHighlights(exported)
		exported.SearchScore = bestNowScore(exported, query.PlaceDecisionFilters) + geoSearchBonus(exported)
		for _, term := range terms {
			if strings.Contains(normalizeSearchText(profileSearchText(exported)), term) {
				exported.SearchScore += 8
			}
		}
		items = append(items, exported)
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].SearchScore > items[j].SearchScore
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func defaultSearchSuggestions(limit int) []model.SearchSuggestion {
	items := []model.SearchSuggestion{
		{Label: "外籍友好", Value: "外籍友好", Kind: "audience", Reason: "高消费力用户常用筛选"},
		{Label: "安静咖啡", Value: "安静 咖啡", Kind: "intent", Reason: "适合独处"},
		{Label: "静安", Value: "静安", Kind: "district", Reason: "热门片区"},
		{Label: "天台机位", Value: "天台机位", Kind: "place", Reason: "适合拍照"},
		{Label: "免费", Value: "免费", Kind: "budget", Reason: "低预算"},
		{Label: "深夜", Value: "深夜", Kind: "time", Reason: "时段搜索"},
		{Label: "Wi-Fi 插座", Value: "wifi outlet", Kind: "facility", Reason: "设施搜索"},
		{Label: "不用预约", Value: "no reservation", Kind: "access", Reason: "规则搜索"},
	}
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func appendUniqueSuggestions(items []model.SearchSuggestion, values ...model.SearchSuggestion) []model.SearchSuggestion {
	seen := make(map[string]bool, len(items)+len(values))
	result := make([]model.SearchSuggestion, 0, len(items)+len(values))
	for _, item := range items {
		key := normalizeSearchText(item.Kind + ":" + item.Value)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, item)
	}
	for _, value := range values {
		key := normalizeSearchText(value.Kind + ":" + value.Value)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, value)
	}
	return result
}

func (s *Store) refreshDecisionProfileLocked(place *placeState, now time.Time) {
	if now.IsZero() {
		now = time.Now()
	}

	evidence := map[string]model.EvidenceSummary{}
	intentTags := map[string]bool{}
	accessTags := map[string]bool{}
	sceneTags := map[string]bool{}
	audienceTags := map[string]bool{}

	addIntent := func(tag string, confidence float64, sources ...model.EvidenceSource) {
		intentTags[tag] = true
		addEvidence(evidence, tag, confidence, sources...)
	}
	addAccess := func(tag string, confidence float64, sources ...model.EvidenceSource) {
		accessTags[tag] = true
		addEvidence(evidence, tag, confidence, sources...)
	}
	addScene := func(tag string, confidence float64, sources ...model.EvidenceSource) {
		sceneTags[tag] = true
		addEvidence(evidence, tag, confidence, sources...)
	}
	addAudience := func(tag string, confidence float64, sources ...model.EvidenceSource) {
		audienceTags[tag] = true
		addEvidence(evidence, tag, confidence, sources...)
	}

	text := normalizedPlaceText(place.base)
	if strings.EqualFold(place.base.Status, "ACTIVE") || strings.EqualFold(place.base.Status, "OPEN") {
		addAccess("open", 0.78, factSource("status", place.base.Status))
		addIntent("now", 0.62, factSource("status", place.base.Status))
	}
	if containsAny(text, "现在", "夜里", "下午", "全天开放", "周末", "10:00", "18:00") {
		addIntent("now", 0.7, factSource("times", strings.Join(place.base.Times, " ")))
	}
	if place.base.DistanceKilometers <= 0.8 {
		addAccess("walk", 0.95, factSource("distance_km", strconv.FormatFloat(place.base.DistanceKilometers, 'f', 1, 64)))
	}
	if place.base.DistanceKilometers <= 2 {
		addAccess("nearby", 0.9, factSource("distance_km", strconv.FormatFloat(place.base.DistanceKilometers, 'f', 1, 64)))
	}
	if containsAny(text, "路", "湾", "桥", "静安", "徐汇", "普陀") {
		addAccess("metro", 0.58, factSource("address_text", place.base.AddressText))
	}
	if !containsAny(text, "预约") || containsAny(text, "无需预约") {
		addAccess("no-reservation", 0.74, factSource("facilities", strings.Join(place.base.Facilities, " ")))
	}

	if containsAny(text, "久坐", "不催人", "插座", "wi-fi", "wifi", "坐二十分钟", "可久坐") {
		addIntent("stay", 0.82, factSource("facilities", strings.Join(place.base.Facilities, " ")))
		addScene("long-stay", 0.82, factSource("facilities", strings.Join(place.base.Facilities, " ")))
		addScene("seated", 0.78, factSource("facilities", strings.Join(place.base.Facilities, " ")))
	}
	if containsAny(text, "带朋友", "聊天", "市集", "适合约人", "多人") {
		addIntent("social", 0.75, factSource("best_for", strings.Join(place.base.BestFor, " ")))
		addScene("chat", 0.72, factSource("best_for", strings.Join(place.base.BestFor, " ")))
	}
	if containsAny(text, "独处", "安静", "耳机", "低打扰") {
		addIntent("solo", 0.78, factSource("best_for", strings.Join(place.base.BestFor, " ")))
		addScene("quiet", 0.76, factSource("best_for", strings.Join(place.base.BestFor, " ")))
	}
	if place.base.Category == "SHOOT" || containsAny(text, "出片", "机位", "逆光", "拍照", "天台") {
		addIntent("photo", 0.86, factSource("category", place.base.Category))
		addScene("photo", 0.84, factSource("category", place.base.Category))
	}
	if place.base.Category == "REST" || containsAny(text, "舒服", "慢下来", "发呆", "放空", "休息") {
		addIntent("relax", 0.8, factSource("category", place.base.Category))
		addScene("rest", 0.82, factSource("category", place.base.Category))
	}
	if place.base.DistanceKilometers <= 1.2 {
		addIntent("route", 0.7, factSource("distance_km", strconv.FormatFloat(place.base.DistanceKilometers, 'f', 1, 64)))
	}
	if containsAny(text, "热闹", "市集", "挤") {
		addScene("lively", 0.72, factSource("list_note", place.base.ListNote))
	}
	if place.base.CurrentPresence <= 12 && !containsAny(text, "排队") {
		addScene("no-queue", 0.7, factSource("current_presence", strconv.Itoa(place.base.CurrentPresence)))
	}
	if place.base.CurrentPresence <= 16 && !containsAny(text, "拥挤", "挤") {
		addScene("low-crowd", 0.68, factSource("current_presence", strconv.Itoa(place.base.CurrentPresence)))
	}

	budgetLevel := deriveBudgetLevel(place.base)
	addEvidence(evidence, "budget:"+budgetLevel, 0.8, factSource("average_spend", place.base.AverageSpend))

	if containsAny(text, "英文", "english", "外籍", "多语言", "咖啡", "市集", "天台") {
		addAudience("language-friendly", 0.64, factSource("business_content", place.base.BusinessContent))
	}
	if len(place.base.LanguageSupport) > 1 {
		addAudience("language-friendly", 0.86, factSource("language_support", strings.Join(place.base.LanguageSupport, " ")))
	}
	if place.base.Verified && len(place.base.LanguageSupport) > 1 {
		addAudience("foreign-friendly", 0.84, factSource("language_support", strings.Join(place.base.LanguageSupport, " ")))
	} else if place.base.Verified && (containsAny(text, "英文", "english", "多语言", "咖啡", "市集", "天台") || place.base.Category != "EAT") {
		addAudience("foreign-friendly", 0.58, factSource("verified", strconv.FormatBool(place.base.Verified)))
	}
	if place.base.Verified && !containsAny(text, "入口不明显", "老板脾气直", "不适合", "注意安全") {
		addAudience("new-user-friendly", 0.72, factSource("verified", strconv.FormatBool(place.base.Verified)))
	}

	consensus := 70 + float64(len(place.tags))*4 + float64(place.base.ID%19)
	if place.base.Verified {
		consensus += 6
	}
	if place.currentLord != 0 {
		consensus += 3
	}
	var supportSum float64
	var objectSum float64
	var recentSignals int
	var contestedSignals int
	for _, tag := range place.tags {
		net := tag.SupportWeightSum - tag.ObjectWeightSum
		decay := timeDecay(now.Sub(maxTime(tag.UpdatedAt, tag.CreatedAt)))
		supportSum += tag.SupportWeightSum * decay
		objectSum += tag.ObjectWeightSum * decay
		if now.Sub(maxTime(tag.UpdatedAt, tag.CreatedAt)) <= 14*24*time.Hour {
			recentSignals++
		}
		if tag.Status == "CONTESTED" || tag.ObjectWeightSum > tag.SupportWeightSum*0.7 {
			contestedSignals++
		}
		tagText := strings.ToLower(tag.TagName)
		source := model.EvidenceSource{
			Type:     "verified_tag",
			Tag:      tag.TagName,
			NetScore: round(net*decay, 2),
		}
		if containsAny(tagText, "安静", "独处", "不催人") {
			addIntent("solo", 0.78, source)
			addScene("quiet", 0.76, source)
		}
		if containsAny(tagText, "久坐", "不催人", "可久坐") {
			addIntent("stay", 0.86, source)
			addScene("long-stay", 0.86, source)
			addScene("seated", 0.76, source)
		}
		if containsAny(tagText, "拍照", "出片", "逆光", "机位") {
			addIntent("photo", 0.86, source)
			addScene("photo", 0.86, source)
		}
		if containsAny(tagText, "热闹", "市集", "带朋友") {
			addIntent("social", 0.76, source)
			addScene("lively", 0.74, source)
		}
		if containsAny(tagText, "拥挤", "排队", "挤") {
			delete(sceneTags, "no-queue")
			delete(sceneTags, "low-crowd")
			addScene("lively", 0.66, source)
		}
	}
	recentSignals += recentArrivalCount(s.arrivals, place.base.ID, now)
	if supportSum > 0 {
		consensus += math.Min(12, supportSum/4)
	}
	dispute := objectSum
	if containsAny(text, "拥挤", "吵", "不适合", "脾气", "挤", "注意安全") {
		dispute += 4
	}
	if contestedSignals > 0 {
		dispute += float64(contestedSignals) * 3
	}
	freshness := float64(recentSignals)*2 + float64(place.base.ID%7)
	rising := float64(recentSignals) + float64(len(place.tags))/2 + float64(place.base.CurrentPresence)/12
	veteran := 0.0
	if place.currentLord != 0 && len(place.tags) >= 3 {
		veteran = math.Min(100, place.lordScores[place.currentLord]+float64(len(place.guides))*2)
	}
	verifiedArrival := math.Min(100, float64(onsiteArrivalCount(s.arrivals, place.base.ID))*12)
	if place.base.Verified {
		verifiedArrival += 35
	}
	lowDispute := math.Max(0, 100-dispute*12)

	if consensus >= 82 {
		addAccess("worth-trip", 0.76, model.EvidenceSource{Type: "profile_score", Field: "consensus_score", Value: strconv.FormatFloat(consensus, 'f', 1, 64)})
	}

	reviewFlags := make([]string, 0)
	if containsAny(text, "注意安全") {
		reviewFlags = append(reviewFlags, "SAFETY_REVIEW")
	}
	if contestedSignals > 0 || dispute >= 6 {
		reviewFlags = append(reviewFlags, "CONSENSUS_CONFLICT")
	}
	if hasMerchantUserConflict(place.base, sceneTags, audienceTags) {
		reviewFlags = append(reviewFlags, "MERCHANT_USER_CONFLICT")
	}
	reviewStatus := "CLEAR"
	if len(reviewFlags) > 0 {
		reviewStatus = "REVIEW_REQUIRED"
	}

	confidence := 0.55
	if place.base.Verified {
		confidence += 0.12
	}
	confidence += math.Min(0.18, float64(len(place.tags))*0.035)
	confidence += math.Min(0.1, float64(recentSignals)*0.02)
	confidence -= math.Min(0.18, dispute*0.015)
	confidence = clamp(confidence, 0.2, 0.98)

	place.profile = model.DecisionProfile{
		IntentTags:   sortedKeys(intentTags),
		AccessTags:   sortedKeys(accessTags),
		SceneTags:    sortedKeys(sceneTags),
		BudgetLevel:  budgetLevel,
		AudienceTags: sortedKeys(audienceTags),
		TrustScores: model.TrustScores{
			Consensus:       round(consensus, 2),
			Freshness:       round(freshness, 2),
			Dispute:         round(dispute, 2),
			VerifiedArrival: round(verifiedArrival, 2),
			Rising:          round(rising, 2),
			Veteran:         round(veteran, 2),
			LowDispute:      round(lowDispute, 2),
		},
		Evidence:     evidence,
		Confidence:   round(confidence, 2),
		ReviewStatus: reviewStatus,
		ReviewFlags:  reviewFlags,
		UpdatedAt:    now,
	}
}

func addEvidence(evidence map[string]model.EvidenceSummary, key string, confidence float64, sources ...model.EvidenceSource) {
	item := evidence[key]
	item.Confidence = math.Max(item.Confidence, confidence)
	item.Sources = append(item.Sources, sources...)
	if len(item.Sources) > 6 {
		item.Sources = item.Sources[:6]
	}
	evidence[key] = item
}

func factSource(field string, value string) model.EvidenceSource {
	return model.EvidenceSource{
		Type:  "merchant_fact",
		Field: field,
		Value: value,
	}
}

func deriveBudgetLevel(place model.Place) string {
	text := strings.ToLower(strings.Join([]string{
		place.AverageSpend,
		place.BusinessContent,
		strings.Join(place.Facilities, " "),
	}, " "))
	switch {
	case containsAny(text, "免费", "无消费"):
		return "free"
	case containsAny(text, "¥180", "¥198", "¥2", "¥3") && containsAny(text, "/人", "人均"):
		return "high"
	case containsAny(text, "¥70", "¥80", "¥90", "¥100", "¥120", "¥150"):
		return "mid"
	case containsAny(text, "¥10", "¥20", "¥25", "¥28", "¥30", "¥32", "¥36", "¥40", "¥42", "¥46", "¥49", "¥58", "¥60", "¥6"):
		return "low"
	default:
		switch place.Category {
		case "REST", "SHOOT":
			return "free"
		case "EAT":
			return "low"
		default:
			return "mid"
		}
	}
}

func hasMerchantUserConflict(place model.Place, sceneTags map[string]bool, audienceTags map[string]bool) bool {
	text := normalizedPlaceText(place)
	if containsAny(text, "无需预约") && containsAny(text, "排队") {
		return true
	}
	if containsAny(text, "可久坐", "不催人") && !sceneTags["long-stay"] {
		return true
	}
	if containsAny(text, "英文", "多语言", "外籍") && !audienceTags["language-friendly"] {
		return true
	}
	return false
}

func sortedKeys(values map[string]bool) []string {
	items := make([]string, 0, len(values))
	for value, enabled := range values {
		if enabled {
			items = append(items, value)
		}
	}
	sort.Strings(items)
	return items
}

func timeDecay(age time.Duration) float64 {
	if age <= 0 {
		return 1
	}
	months := age.Hours() / 24 / 30
	return math.Exp(-0.18 * months)
}

func maxTime(left time.Time, right time.Time) time.Time {
	if left.After(right) {
		return left
	}
	return right
}

func recentArrivalCount(arrivals []*arrivalRecord, placeID int64, now time.Time) int {
	count := 0
	for _, arrival := range arrivals {
		if arrival.PlaceID == placeID && now.Sub(arrival.CreatedAt) <= 14*24*time.Hour {
			count++
		}
	}
	return count
}

func onsiteArrivalCount(arrivals []*arrivalRecord, placeID int64) int {
	count := 0
	for _, arrival := range arrivals {
		if arrival.PlaceID == placeID && arrival.ArrivalType == "ONSITE" {
			count++
		}
	}
	return count
}

func clamp(value float64, min float64, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func matchesDecisionFilters(place model.Place, filters model.PlaceDecisionFilters) bool {
	if filters.Intent != "" && filters.Intent != "all" && !matchesIntent(place, filters.Intent) {
		return false
	}
	if filters.Access != "" && filters.Access != "all" && !matchesAccess(place, filters.Access) {
		return false
	}
	if filters.Trust != "" && filters.Trust != "all" && !matchesTrust(place, filters.Trust) {
		return false
	}
	if filters.Scene != "" && filters.Scene != "all" && !matchesScene(place, filters.Scene) {
		return false
	}
	if filters.Budget != "" && filters.Budget != "all" && !matchesBudget(place, filters.Budget) {
		return false
	}
	if filters.Audience != "" && filters.Audience != "all" && !matchesAudience(place, filters.Audience) {
		return false
	}
	return true
}

func matchesIntent(place model.Place, intent string) bool {
	if hasProfile(place) {
		return containsString(place.DecisionProfile.IntentTags, intent)
	}
	haystack := normalizedPlaceText(place)
	switch intent {
	case "now":
		return containsAny(haystack, "现在", "夜里", "下午")
	case "stay":
		return containsAny(haystack, "久坐", "不催人", "坐", "待", "发呆")
	case "social":
		return containsAny(haystack, "带朋友", "聊天", "市集", "热闹")
	case "solo":
		return containsAny(haystack, "独处", "安静", "耳机")
	case "photo":
		return place.Category == "SHOOT" || containsAny(haystack, "出片", "机位", "逆光", "拍照")
	case "relax":
		return place.Category == "REST" || containsAny(haystack, "安静", "舒服", "慢下来", "发呆")
	case "route":
		return place.DistanceKilometers <= 1.2
	default:
		return true
	}
}

func matchesAccess(place model.Place, access string) bool {
	if hasProfile(place) {
		return containsString(place.DecisionProfile.AccessTags, access)
	}
	switch access {
	case "walk":
		return place.DistanceKilometers <= 0.8
	case "nearby":
		return place.DistanceKilometers <= 2
	case "metro":
		return containsAny(normalizedPlaceText(place), "路", "湾", "桥", "静安", "徐汇")
	case "worth-trip":
		return consensusScore(place) >= 82 || place.Verified
	case "open":
		return strings.EqualFold(place.Status, "ACTIVE") || strings.EqualFold(place.Status, "OPEN")
	case "no-reservation":
		return !containsAny(normalizedPlaceText(place), "预约")
	default:
		return true
	}
}

func matchesTrust(place model.Place, trust string) bool {
	if hasProfile(place) {
		scores := place.DecisionProfile.TrustScores
		switch trust {
		case "high-consensus":
			return scores.Consensus >= 82
		case "verified":
			return place.Verified || scores.VerifiedArrival >= 35
		case "recent":
			return scores.Freshness >= 6
		case "low-dispute":
			return scores.LowDispute >= 65 && scores.Dispute <= 4
		case "fresh":
			return scores.Freshness >= 6
		case "veteran":
			return scores.Veteran >= 80
		case "rising":
			return scores.Rising >= 5
		}
	}
	switch trust {
	case "high-consensus":
		return consensusScore(place) >= 82
	case "verified":
		return place.Verified
	case "recent":
		return containsAny(normalizedPlaceText(place), "现在", "最近", "周末", "夜里", "下午")
	case "low-dispute":
		return !containsAny(normalizedPlaceText(place), "拥挤", "吵", "不适合", "脾气")
	case "fresh":
		return freshnessScore(place) >= 6
	case "veteran":
		return place.CurrentLordID != 0 && len(place.TopTags) >= 3
	case "rising":
		return risingScore(place) >= 5
	default:
		return true
	}
}

func matchesScene(place model.Place, scene string) bool {
	if hasProfile(place) {
		return containsString(place.DecisionProfile.SceneTags, scene)
	}
	haystack := normalizedPlaceText(place)
	switch scene {
	case "quiet":
		return containsAny(haystack, "安静", "独处", "不催人")
	case "lively":
		return containsAny(haystack, "热闹", "市集", "带朋友", "挤")
	case "no-queue":
		return !containsAny(haystack, "挤", "排队")
	case "low-crowd":
		return !containsAny(haystack, "拥挤", "挤", "晚高峰")
	case "seated":
		return containsAny(haystack, "坐", "座", "久坐", "台阶")
	case "long-stay":
		return containsAny(haystack, "久坐", "不催人", "坐二十分钟", "慢下来")
	case "chat":
		return containsAny(haystack, "带朋友", "聊天", "市集")
	case "photo":
		return place.Category == "SHOOT" || containsAny(haystack, "出片", "逆光", "机位")
	case "rest":
		return place.Category == "REST" || containsAny(haystack, "发呆", "舒服", "安静")
	default:
		return true
	}
}

func matchesBudget(place model.Place, budget string) bool {
	if hasProfile(place) {
		if budget == place.DecisionProfile.BudgetLevel {
			return true
		}
		if budget == "high" {
			return place.DecisionProfile.TrustScores.Consensus >= 84 && place.DecisionProfile.BudgetLevel != "free"
		}
		return false
	}
	switch budget {
	case "free":
		return place.Category == "REST" || place.Category == "SHOOT"
	case "low":
		return place.Category == "EAT" || place.Category == "REST"
	case "mid":
		return place.Category == "PLAY" || place.Category == "EAT"
	case "high":
		return consensusScore(place) >= 84
	default:
		return true
	}
}

func matchesAudience(place model.Place, audience string) bool {
	if hasProfile(place) {
		return containsString(place.DecisionProfile.AudienceTags, audience)
	}
	haystack := normalizedPlaceText(place)
	switch audience {
	case "foreign-friendly":
		return place.Verified && (place.Category == "EAT" || place.Category == "SHOOT" || place.Category == "REST")
	case "language-friendly":
		return place.Verified || containsAny(haystack, "咖啡", "市集", "天台")
	case "new-user-friendly":
		return place.Verified && !containsAny(haystack, "入口", "老板脾气直", "不适合")
	default:
		return true
	}
}

func sortPlaces(items []model.Place, filters model.PlaceDecisionFilters) {
	sortMode := strings.TrimSpace(strings.ToLower(filters.Sort))
	if sortMode == "" || sortMode == "all" {
		sortMode = "consensus"
	}

	sort.SliceStable(items, func(i, j int) bool {
		left := items[i]
		right := items[j]
		switch sortMode {
		case "distance":
			return left.DistanceKilometers < right.DistanceKilometers
		case "onsite", "verified":
			if left.Verified != right.Verified {
				return left.Verified
			}
			return verifiedArrivalScore(left) > verifiedArrivalScore(right)
		case "fresh":
			return freshnessScore(left) > freshnessScore(right)
		case "low-dispute":
			return disputeScore(left) < disputeScore(right)
		case "best-now":
			return bestNowScore(left, filters) > bestNowScore(right, filters)
		default:
			return consensusScore(left) > consensusScore(right)
		}
	})
}

func consensusScore(place model.Place) float64 {
	if hasProfile(place) {
		return place.DecisionProfile.TrustScores.Consensus
	}
	score := 70 + float64(len(place.TopTags))*4 + float64(place.ID%19)
	if place.Verified {
		score += 6
	}
	if place.CurrentLordID != 0 {
		score += 3
	}
	return score
}

func freshnessScore(place model.Place) float64 {
	if hasProfile(place) {
		return place.DecisionProfile.TrustScores.Freshness
	}
	score := float64(place.ID % 10)
	if containsAny(normalizedPlaceText(place), "现在", "最近", "周末", "夜里", "下午") {
		score += 4
	}
	return score
}

func risingScore(place model.Place) float64 {
	if hasProfile(place) {
		return place.DecisionProfile.TrustScores.Rising
	}
	return float64(place.ID%7) + float64(len(place.TopTags))
}

func disputeScore(place model.Place) float64 {
	if hasProfile(place) {
		return place.DecisionProfile.TrustScores.Dispute
	}
	score := 0.0
	if containsAny(normalizedPlaceText(place), "拥挤", "吵", "不适合", "脾气", "挤") {
		score += 4
	}
	if !place.Verified {
		score += 2
	}
	return score
}

func bestNowScore(place model.Place, filters model.PlaceDecisionFilters) float64 {
	score := consensusScore(place) - place.DistanceKilometers*4 + freshnessScore(place)*1.2 - disputeScore(place)*1.5
	if matchesIntent(place, filters.Intent) {
		score += 6
	}
	if matchesScene(place, filters.Scene) {
		score += 4
	}
	if containsAny(normalizedPlaceText(place), "现在") {
		score += 5
	}
	if hasProfile(place) && containsString(place.DecisionProfile.AccessTags, "open") {
		score += 4
	}
	return score
}

func verifiedArrivalScore(place model.Place) float64 {
	if hasProfile(place) {
		return place.DecisionProfile.TrustScores.VerifiedArrival
	}
	if place.Verified {
		return 35
	}
	return 0
}

func hasProfile(place model.Place) bool {
	return !place.DecisionProfile.UpdatedAt.IsZero()
}

func containsString(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func appendUnique(items []string, values ...string) []string {
	seen := make(map[string]bool, len(items)+len(values))
	next := make([]string, 0, len(items)+len(values))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		next = append(next, item)
	}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		next = append(next, value)
	}
	return next
}

func normalizedPlaceText(place model.Place) string {
	parts := []string{
		place.Name,
		place.Category,
		place.Subcategory,
		place.District,
		place.AddressText,
		place.CurrentGuideText,
		place.ListNote,
		place.OpeningHours,
		place.BusinessContent,
		place.AverageSpend,
		strings.Join(place.SignatureItems, " "),
		menuItemText(place.MenuItems),
		strings.Join(place.Facilities, " "),
		strings.Join(place.LanguageSupport, " "),
		strings.Join(place.PaymentOptions, " "),
		strings.Join(place.BestFor, " "),
		strings.Join(place.Times, " "),
		tagTitles(place.TopTags),
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func menuItemText(items []model.MenuItem) string {
	parts := make([]string, 0, len(items)*3)
	for _, item := range items {
		parts = append(parts, item.Name, item.Price, item.Note)
	}
	return strings.Join(parts, " ")
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func containsPlaceID(items []int64, placeID int64) bool {
	for _, item := range items {
		if item == placeID {
			return true
		}
	}
	return false
}

func round(value float64, precision int) float64 {
	pow := math.Pow(10, float64(precision))
	return math.Round(value*pow) / pow
}

func haversineMeters(lat1 float64, lng1 float64, lat2 float64, lng2 float64) float64 {
	const earthRadiusMeters = 6371000.0
	rad := func(value float64) float64 {
		return value * math.Pi / 180
	}
	dLat := rad(lat2 - lat1)
	dLng := rad(lng2 - lng1)
	lat1 = rad(lat1)
	lat2 = rad(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLng/2)*math.Sin(dLng/2)*math.Cos(lat1)*math.Cos(lat2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusMeters * c
}
