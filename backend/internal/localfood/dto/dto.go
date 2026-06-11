package dto

type RegionItem struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	RegionType         string  `json:"region_type"`
	Description        string  `json:"description"`
	FoodCultureSummary string  `json:"food_culture_summary"`
	CenterLat          float64 `json:"center_lat"`
	CenterLng          float64 `json:"center_lng"`
}

type RegionListResponse struct {
	Items []RegionItem `json:"items"`
}

type FoodItem struct {
	ID                      int64    `json:"id"`
	Name                    string   `json:"name"`
	RegionID                int64    `json:"region_id"`
	Category                string   `json:"category"`
	SeasonStartMonth        int      `json:"season_start_month,omitempty"`
	SeasonEndMonth          int      `json:"season_end_month,omitempty"`
	BestMonths              []int    `json:"best_months"`
	Description             string   `json:"description"`
	LocalReason             string   `json:"local_reason"`
	CommonMisunderstandings []string `json:"common_misunderstandings"`
	Status                  string   `json:"status"`
	VerifiedAt              string   `json:"verified_at,omitempty"`
}

type FoodListResponse struct {
	Items []FoodItem `json:"items"`
}

type FoodDetailResponse struct {
	FoodItem
	Region         RegionItem          `json:"region"`
	SupplySummary  SupplySummary       `json:"supply_summary"`
	ShopCandidates []ShopCandidateItem `json:"shop_candidates"`
	RecentEvidence []EvidenceItem      `json:"recent_evidence"`
}

type SupplySummary struct {
	AvailableCount   int    `json:"available_count"`
	ComingSoonCount  int    `json:"coming_soon_count"`
	SoldOutCount     int    `json:"sold_out_count"`
	SeasonEndedCount int    `json:"season_ended_count"`
	PrimaryStatus    string `json:"primary_status"`
	LatestStatusAt   string `json:"latest_status_at,omitempty"`
}

type ShopItem struct {
	ID                        int64   `json:"id"`
	LegacyPlaceID             *int64  `json:"legacy_place_id,omitempty"`
	Name                      string  `json:"name"`
	RegionID                  int64   `json:"region_id"`
	Address                   string  `json:"address"`
	GeoLat                    float64 `json:"geo_lat"`
	GeoLng                    float64 `json:"geo_lng"`
	BusinessHours             string  `json:"business_hours"`
	PriceRange                string  `json:"price_range"`
	ShopType                  string  `json:"shop_type"`
	Status                    string  `json:"status"`
	TouristRiskLevel          string  `json:"tourist_risk_level"`
	StabilityScore            float64 `json:"stability_score"`
	LastVerifiedAt            string  `json:"last_verified_at,omitempty"`
	CertificationStatus       string  `json:"certification_status"`
	CertifiedUntil            string  `json:"certified_until,omitempty"`
	CanPublishOfficialUpdates bool    `json:"can_publish_official_updates"`
}

type ShopCandidateItem struct {
	FoodShopID            int64    `json:"food_shop_id"`
	Shop                  ShopItem `json:"shop"`
	SignatureLevel        string   `json:"signature_level"`
	SupplyType            string   `json:"supply_type"`
	CurrentSupplyStatus   string   `json:"current_supply_status"`
	LatestStatusSource    string   `json:"latest_status_source"`
	LatestStatusAt        string   `json:"latest_status_at"`
	DishEvaluationSummary string   `json:"dish_evaluation_summary"`
	LocalityFit           string   `json:"locality_fit"`
	AuthenticityNote      string   `json:"authenticity_note"`
	RepeatVisitCount      int      `json:"repeat_visit_count"`
	EvidenceCount         int      `json:"evidence_count"`
	DisputeSummary        string   `json:"dispute_summary"`
	RiskTags              []string `json:"risk_tags"`
}

type ShopListResponse struct {
	Items []ShopCandidateItem `json:"items"`
}

type ShopDetailResponse struct {
	ShopItem
	Region         RegionItem     `json:"region"`
	FeaturedFoods  []FoodShopItem `json:"featured_foods"`
	RecentEvidence []EvidenceItem `json:"recent_evidence"`
}

type FoodShopItem struct {
	FoodShopID            int64    `json:"food_shop_id"`
	Food                  FoodItem `json:"food"`
	SignatureLevel        string   `json:"signature_level"`
	SupplyType            string   `json:"supply_type"`
	CurrentSupplyStatus   string   `json:"current_supply_status"`
	LatestStatusSource    string   `json:"latest_status_source"`
	LatestStatusAt        string   `json:"latest_status_at"`
	DishEvaluationSummary string   `json:"dish_evaluation_summary"`
	LocalityFit           string   `json:"locality_fit"`
	AuthenticityNote      string   `json:"authenticity_note"`
	RepeatVisitCount      int      `json:"repeat_visit_count"`
	EvidenceCount         int      `json:"evidence_count"`
	DisputeSummary        string   `json:"dispute_summary"`
	RiskTags              []string `json:"risk_tags"`
}

type EvidenceItem struct {
	ID              int64      `json:"id"`
	Hunter          HunterItem `json:"hunter"`
	FoodItemID      int64      `json:"food_item_id"`
	FoodName        string     `json:"food_name"`
	ShopID          int64      `json:"shop_id"`
	ShopName        string     `json:"shop_name"`
	VisitedAt       string     `json:"visited_at"`
	PostedAt        string     `json:"posted_at"`
	Photos          []string   `json:"photos"`
	OrderedItems    []string   `json:"ordered_items"`
	PricePaid       string     `json:"price_paid"`
	Recommendation  string     `json:"recommendation"`
	Reason          string     `json:"reason"`
	LocalityComment string     `json:"locality_comment"`
	TouristComment  string     `json:"tourist_comment"`
	StatusObserved  string     `json:"status_observed"`
	IsRepeatVisit   bool       `json:"is_repeat_visit"`
}

type EvidenceListResponse struct {
	Items []EvidenceItem `json:"items"`
}

type DiscoveryLeadItem struct {
	ID                 int64         `json:"id"`
	LeadType           string        `json:"lead_type"`
	Region             RegionItem    `json:"region"`
	Food               *FoodItem     `json:"food,omitempty"`
	Shop               *ShopItem     `json:"shop,omitempty"`
	FoodShopID         int64         `json:"food_shop_id,omitempty"`
	SourceType         string        `json:"source_type"`
	SourceLabel        string        `json:"source_label"`
	Title              string        `json:"title"`
	Body               string        `json:"body"`
	VerificationStatus string        `json:"verification_status"`
	HappenedAt         string        `json:"happened_at"`
	CreatedAt          string        `json:"created_at"`
	Status             string        `json:"status,omitempty"`
	Recommendation     string        `json:"recommendation,omitempty"`
	Evidence           *EvidenceItem `json:"evidence,omitempty"`
}

type DiscoveryLeadListResponse struct {
	Items []DiscoveryLeadItem `json:"items"`
}

type CreateEvidenceRequest struct {
	HunterID        int64    `json:"hunter_id"`
	FoodItemID      int64    `json:"food_item_id"`
	ShopID          int64    `json:"shop_id"`
	VisitedAt       string   `json:"visited_at"`
	Photos          []string `json:"photos"`
	OrderedItems    []string `json:"ordered_items"`
	PricePaid       string   `json:"price_paid"`
	Recommendation  string   `json:"recommendation"`
	Reason          string   `json:"reason"`
	LocalityComment string   `json:"locality_comment"`
	TouristComment  string   `json:"tourist_comment"`
	StatusObserved  string   `json:"status_observed"`
	IsRepeatVisit   bool     `json:"is_repeat_visit"`
}

type HunterItem struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	HomeRegionID     int64   `json:"home_region_id"`
	TrustScore       float64 `json:"trust_score"`
	DisclosureStatus string  `json:"disclosure_status"`
}

type SearchResultItem struct {
	Type          string   `json:"type"`
	ID            int64    `json:"id"`
	Label         string   `json:"label"`
	Subtitle      string   `json:"subtitle"`
	RegionID      int64    `json:"region_id,omitempty"`
	RegionName    string   `json:"region_name,omitempty"`
	Status        string   `json:"status,omitempty"`
	HighlightTags []string `json:"highlight_tags"`
}

type SearchResponse struct {
	Query string             `json:"query"`
	Total int                `json:"total"`
	Items []SearchResultItem `json:"items"`
}

type SupplyStatusLogItem struct {
	ID         int64  `json:"id"`
	FoodShopID int64  `json:"food_shop_id"`
	Status     string `json:"status"`
	SourceType string `json:"source_type"`
	SourceID   int64  `json:"source_id"`
	Note       string `json:"note"`
	CreatedAt  string `json:"created_at"`
	ValidUntil string `json:"valid_until,omitempty"`
}

type CreateSupplyStatusLogRequest struct {
	Status     string `json:"status"`
	SourceType string `json:"source_type"`
	SourceID   int64  `json:"source_id"`
	Note       string `json:"note"`
	ValidUntil string `json:"valid_until"`
}

type SavedItem struct {
	ID         int64  `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
	Label      string `json:"label"`
	Subtitle   string `json:"subtitle"`
	Status     string `json:"status,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type SavedItemListResponse struct {
	Items []SavedItem `json:"items"`
}

type SaveItemRequest struct {
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
}

type SavedItemState struct {
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
	Saved      bool   `json:"saved"`
}

type SubscriptionItem struct {
	ID               int64  `json:"id"`
	SubscriptionType string `json:"subscription_type"`
	TargetType       string `json:"target_type"`
	TargetID         int64  `json:"target_id"`
	Label            string `json:"label"`
	Subtitle         string `json:"subtitle"`
	NotifyChannel    string `json:"notify_channel"`
	Status           string `json:"status"`
	CreatedAt        string `json:"created_at"`
}

type SubscriptionListResponse struct {
	Items []SubscriptionItem `json:"items"`
}

type CreateSubscriptionRequest struct {
	SubscriptionType string `json:"subscription_type"`
	TargetType       string `json:"target_type"`
	TargetID         int64  `json:"target_id"`
	NotifyChannel    string `json:"notify_channel"`
}

type ShopCertificationItem struct {
	ID        int64   `json:"id"`
	ShopID    int64   `json:"shop_id"`
	Status    string  `json:"status"`
	FeePaid   float64 `json:"fee_paid"`
	PaymentID string  `json:"payment_id,omitempty"`
	StartedAt string  `json:"started_at"`
	ExpiresAt string  `json:"expires_at"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type CreateShopCertificationRequest struct {
	PaymentID string `json:"payment_id"`
}

type ShopUpdateItem struct {
	ID        int64  `json:"id"`
	ShopID    int64  `json:"shop_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ShopUpdateListResponse struct {
	Items []ShopUpdateItem `json:"items"`
}

type CreateShopUpdateRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
