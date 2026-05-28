package model

import "time"

type TagSummary struct {
	Title string `json:"title"`
}

type MenuItem struct {
	Name  string `json:"name"`
	Price string `json:"price"`
	Note  string `json:"note,omitempty"`
}

type Place struct {
	ID                 int64        `json:"place_id"`
	Slug               string       `json:"slug"`
	Name               string       `json:"place_name"`
	Category           string       `json:"category"`
	Subcategory        string       `json:"subcategory,omitempty"`
	CityCode           string       `json:"city_code"`
	District           string       `json:"district"`
	AddressText        string       `json:"address_text"`
	Status             string       `json:"status"`
	CurrentLordID      int64        `json:"current_lord_id"`
	CurrentLordName    string       `json:"current_lord_nickname"`
	CurrentGuideText   string       `json:"current_guide_text"`
	Latitude           float64      `json:"lat"`
	Longitude          float64      `json:"lng"`
	DistanceKilometers float64      `json:"distance_km"`
	Verified           bool         `json:"verified"`
	BestFor            []string     `json:"best_for"`
	Times              []string     `json:"times"`
	TopTags            []TagSummary `json:"top_tags"`
	ImageURL           string       `json:"image_url"`
	ListNote           string       `json:"list_note"`
	OpeningHours       string       `json:"opening_hours"`
	BusinessContent    string       `json:"business_content"`
	AverageSpend       string       `json:"average_spend"`
	SignatureItems     []string     `json:"signature_items"`
	MenuItems          []MenuItem   `json:"menu_items"`
	Facilities         []string     `json:"facilities"`
	LanguageSupport    []string     `json:"language_support"`
	PaymentOptions     []string     `json:"payment_options"`
	CurrentPresence    int          `json:"current_presence"`
	DecisionProfile    DecisionProfile
	SearchReason       string   `json:"-"`
	SearchHighlights   []string `json:"-"`
	SearchScore        float64  `json:"-"`
}

type DecisionProfile struct {
	IntentTags   []string                   `json:"intent_tags"`
	AccessTags   []string                   `json:"access_tags"`
	SceneTags    []string                   `json:"scene_tags"`
	BudgetLevel  string                     `json:"budget_level"`
	AudienceTags []string                   `json:"audience_tags"`
	TrustScores  TrustScores                `json:"trust_scores"`
	Evidence     map[string]EvidenceSummary `json:"evidence"`
	Confidence   float64                    `json:"confidence"`
	ReviewStatus string                     `json:"review_status"`
	ReviewFlags  []string                   `json:"review_flags"`
	UpdatedAt    time.Time                  `json:"updated_at"`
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

type EvidenceSummary struct {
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

type ViewportQuery struct {
	MinLat float64
	MinLng float64
	MaxLat float64
	MaxLng float64
	Zoom   int
	PlaceDecisionFilters
}

type SearchQuery struct {
	Query    string
	Page     int
	PageSize int
	PlaceDecisionFilters
}

type SearchInsight struct {
	Suggestions    []SearchSuggestion
	DidYouMean     string
	EmptyHints     []SearchSuggestion
	RecentTerms    []SearchSuggestion
	HotTerms       []SearchSuggestion
	ParsedTerms    []string
	SearchScope    string
	FallbackPlaces []Place
}

type SearchSuggestion struct {
	Label  string
	Value  string
	Kind   string
	Reason string
	Count  int
}

type PlaceDecisionFilters struct {
	Category string
	CityCode string
	Intent   string
	Access   string
	Trust    string
	Scene    string
	Budget   string
	Audience string
	Sort     string
}
