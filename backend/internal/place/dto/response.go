package dto

type ViewportItem struct {
	PlaceID             int64    `json:"place_id"`
	PlaceName           string   `json:"place_name"`
	Category            string   `json:"category"`
	CityCode            string   `json:"city_code"`
	District            string   `json:"district"`
	Lat                 float64  `json:"lat"`
	Lng                 float64  `json:"lng"`
	Status              string   `json:"status"`
	Verified            bool     `json:"verified"`
	CurrentLordNickname string   `json:"current_lord_nickname"`
	CurrentGuideText    string   `json:"current_guide_text"`
	TopTags             []string `json:"top_tags"`
}

type SearchItem struct {
	PlaceID         int64    `json:"place_id"`
	PlaceName       string   `json:"place_name"`
	Category        string   `json:"category"`
	CityCode        string   `json:"city_code"`
	District        string   `json:"district"`
	Status          string   `json:"status"`
	DistanceKM      float64  `json:"distance_km"`
	Verified        bool     `json:"verified"`
	ImageURL        string   `json:"image_url"`
	ListNote        string   `json:"list_note"`
	CurrentLord     string   `json:"current_lord_nickname"`
	MatchReason     string   `json:"match_reason"`
	HighlightTags   []string `json:"highlight_tags"`
	BudgetLevel     string   `json:"budget_level"`
	AudienceTags    []string `json:"audience_tags"`
	LanguageSupport []string `json:"language_support"`
}

type SearchSuggestion struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Kind   string `json:"kind"`
	Reason string `json:"reason,omitempty"`
	Count  int    `json:"count,omitempty"`
}

type SearchResponse struct {
	Total         int                `json:"total"`
	Page          int                `json:"page"`
	PageSize      int                `json:"page_size"`
	Items         []SearchItem       `json:"items"`
	Suggestions   []SearchSuggestion `json:"suggestions"`
	DidYouMean    string             `json:"did_you_mean,omitempty"`
	EmptyHints    []SearchSuggestion `json:"empty_hints"`
	RecentTerms   []SearchSuggestion `json:"recent_terms"`
	HotTerms      []SearchSuggestion `json:"hot_terms"`
	ParsedTerms   []string           `json:"parsed_terms"`
	SearchScope   string             `json:"search_scope"`
	FallbackItems []SearchItem       `json:"fallback_items"`
}

type PlaceImage struct {
	ImageID int64  `json:"image_id"`
	URL     string `json:"url"`
}

type MenuItem struct {
	Name  string `json:"name"`
	Price string `json:"price"`
	Note  string `json:"note,omitempty"`
}

type PlaceTag struct {
	TagID     int64   `json:"tag_id"`
	Dimension string  `json:"dimension"`
	TagName   string  `json:"tag_name"`
	Status    string  `json:"status"`
	NetScore  float64 `json:"net_score"`
}

type DecisionProfile struct {
	IntentTags   []string                `json:"intent_tags"`
	AccessTags   []string                `json:"access_tags"`
	SceneTags    []string                `json:"scene_tags"`
	BudgetLevel  string                  `json:"budget_level"`
	AudienceTags []string                `json:"audience_tags"`
	TrustScores  TrustScores             `json:"trust_scores"`
	Evidence     map[string]EvidenceItem `json:"evidence"`
	Confidence   float64                 `json:"confidence"`
	ReviewStatus string                  `json:"review_status"`
	ReviewFlags  []string                `json:"review_flags"`
	UpdatedAt    string                  `json:"updated_at"`
}

type TrustScores struct {
	Consensus       float64 `json:"consensus"`
	Freshness       float64 `json:"freshness"`
	Dispute         float64 `json:"dispute"`
	VerifiedArrival float64 `json:"verified_arrival"`
	Rising          float64 `json:"rising"`
	Veteran         float64 `json:"veteran"`
	LowDispute      float64 `json:"low_dispute"`
}

type EvidenceItem struct {
	Sources    []EvidenceSource `json:"sources"`
	Confidence float64          `json:"confidence"`
}

type EvidenceSource struct {
	Type     string  `json:"type"`
	Field    string  `json:"field,omitempty"`
	Value    string  `json:"value,omitempty"`
	Tag      string  `json:"tag,omitempty"`
	NetScore float64 `json:"net_score,omitempty"`
}

type PlaceDetailResponse struct {
	PlaceID         int64           `json:"place_id"`
	Slug            string          `json:"slug"`
	PlaceName       string          `json:"place_name"`
	Category        string          `json:"category"`
	Subcategory     string          `json:"subcategory,omitempty"`
	CityCode        string          `json:"city_code"`
	District        string          `json:"district"`
	AddressText     string          `json:"address_text"`
	Status          string          `json:"status"`
	Verified        bool            `json:"verified"`
	DistanceKM      float64         `json:"distance_km"`
	BestFor         []string        `json:"best_for"`
	Times           []string        `json:"times"`
	ListNote        string          `json:"list_note"`
	OpeningHours    string          `json:"opening_hours"`
	BusinessContent string          `json:"business_content"`
	AverageSpend    string          `json:"average_spend"`
	SignatureItems  []string        `json:"signature_items"`
	MenuItems       []MenuItem      `json:"menu_items"`
	Facilities      []string        `json:"facilities"`
	LanguageSupport []string        `json:"language_support"`
	PaymentOptions  []string        `json:"payment_options"`
	CurrentPresence int             `json:"current_presence"`
	CurrentLord     CurrentLord     `json:"current_lord"`
	CurrentGuide    CurrentGuide    `json:"current_guide"`
	Images          []PlaceImage    `json:"images"`
	Tags            []PlaceTag      `json:"tags"`
	DecisionProfile DecisionProfile `json:"decision_profile"`
}

type CurrentLord struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
}

type CurrentGuide struct {
	GuideID   int64  `json:"guide_id"`
	GuideText string `json:"guide_text"`
}
