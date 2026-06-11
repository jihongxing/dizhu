package localfood

import "time"

type RegionType string

const (
	RegionTypeProvince   RegionType = "province"
	RegionTypeCity       RegionType = "city"
	RegionTypeDistrict   RegionType = "district"
	RegionTypeTown       RegionType = "town"
	RegionTypeScenicArea RegionType = "scenic_area"
)

type FoodCategory string

const (
	FoodCategorySeasonal        FoodCategory = "seasonal"
	FoodCategoryLocalSignature  FoodCategory = "local_signature"
	FoodCategoryLongTermClassic FoodCategory = "long_term_classic"
	FoodCategoryFestival        FoodCategory = "festival"
	FoodCategoryIngredient      FoodCategory = "ingredient"
)

type FoodStatus string

const (
	FoodStatusPending  FoodStatus = "pending"
	FoodStatusVerified FoodStatus = "verified"
	FoodStatusDisputed FoodStatus = "disputed"
	FoodStatusArchived FoodStatus = "archived"
)

type ShopStatus string

const (
	ShopStatusOpen              ShopStatus = "open"
	ShopStatusClosed            ShopStatus = "closed"
	ShopStatusTemporarilyClosed ShopStatus = "temporarily_closed"
	ShopStatusUnknown           ShopStatus = "unknown"
)

type CertificationStatus string

const (
	CertificationStatusUncertified CertificationStatus = "uncertified"
	CertificationStatusCertified   CertificationStatus = "certified"
	CertificationStatusExpired     CertificationStatus = "expired"
	CertificationStatusRevoked     CertificationStatus = "revoked"
)

type SignatureLevel string

const (
	SignatureLevelMustTry     SignatureLevel = "must_try"
	SignatureLevelRecommended SignatureLevel = "recommended"
	SignatureLevelOptional    SignatureLevel = "optional"
	SignatureLevelDisputed    SignatureLevel = "disputed"
)

type SupplyType string

const (
	SupplyTypeSeasonal   SupplyType = "seasonal"
	SupplyTypeLongTerm   SupplyType = "long_term"
	SupplyTypeOccasional SupplyType = "occasional"
	SupplyTypeUnknown    SupplyType = "unknown"
)

type SupplyStatus string

const (
	SupplyStatusAvailable              SupplyStatus = "available"
	SupplyStatusComingSoon             SupplyStatus = "coming_soon"
	SupplyStatusSoldOutToday           SupplyStatus = "sold_out_today"
	SupplyStatusSeasonEnded            SupplyStatus = "season_ended"
	SupplyStatusTemporarilyUnavailable SupplyStatus = "temporarily_unavailable"
	SupplyStatusUnknown                SupplyStatus = "unknown"
)

type StatusSource string

const (
	StatusSourceHunter         StatusSource = "hunter"
	StatusSourceShopOwner      StatusSource = "shop_owner"
	StatusSourcePlatformEditor StatusSource = "platform_editor"
)

type Recommendation string

const (
	RecommendationRecommend    Recommendation = "recommend"
	RecommendationNeutral      Recommendation = "neutral"
	RecommendationNotRecommend Recommendation = "not_recommend"
)

type ProfileTargetType string

const (
	ProfileTargetFoodItem ProfileTargetType = "food_item"
	ProfileTargetShop     ProfileTargetType = "shop"
	ProfileTargetRegion   ProfileTargetType = "region"
)

type SubscriptionType string

const (
	SubscriptionFoodSupplyStatus SubscriptionType = "food_supply_status"
	SubscriptionShopUpdates      SubscriptionType = "shop_updates"
	SubscriptionRegionSeasonal   SubscriptionType = "region_seasonal"
)

type DiscoveryLeadType string

const (
	DiscoveryLeadNewDish                           DiscoveryLeadType = "new_dish"
	DiscoveryLeadNewShop                           DiscoveryLeadType = "new_shop"
	DiscoveryLeadStatusChange                      DiscoveryLeadType = "status_change"
	DiscoveryLeadRepeatVisit                       DiscoveryLeadType = "repeat_visit"
	DiscoveryLeadDisputeUpdate                     DiscoveryLeadType = "dispute_update"
	DiscoveryLeadOfficialUpdatePendingVerification DiscoveryLeadType = "official_update_pending_verification"
)

type DiscoveryLeadSourceType string

const (
	DiscoveryLeadSourceHunter         DiscoveryLeadSourceType = "hunter"
	DiscoveryLeadSourceUser           DiscoveryLeadSourceType = "user"
	DiscoveryLeadSourceShopOwner      DiscoveryLeadSourceType = "shop_owner"
	DiscoveryLeadSourcePlatformEditor DiscoveryLeadSourceType = "platform_editor"
)

type DiscoveryLeadVerificationStatus string

const (
	DiscoveryLeadPending   DiscoveryLeadVerificationStatus = "pending"
	DiscoveryLeadConfirmed DiscoveryLeadVerificationStatus = "confirmed"
	DiscoveryLeadDisputed  DiscoveryLeadVerificationStatus = "disputed"
	DiscoveryLeadExpired   DiscoveryLeadVerificationStatus = "expired"
)

type Region struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	ParentRegionID     *int64     `json:"parent_region_id,omitempty"`
	RegionType         RegionType `json:"region_type"`
	Description        string     `json:"description"`
	FoodCultureSummary string     `json:"food_culture_summary"`
	CenterLat          float64    `json:"center_lat"`
	CenterLng          float64    `json:"center_lng"`
}

type FoodItem struct {
	ID                      int64        `json:"id"`
	Name                    string       `json:"name"`
	RegionID                int64        `json:"region_id"`
	Category                FoodCategory `json:"category"`
	SeasonStartMonth        int          `json:"season_start_month,omitempty"`
	SeasonEndMonth          int          `json:"season_end_month,omitempty"`
	BestMonths              []int        `json:"best_months"`
	Description             string       `json:"description"`
	LocalReason             string       `json:"local_reason"`
	CommonMisunderstandings []string     `json:"common_misunderstandings"`
	Status                  FoodStatus   `json:"status"`
	CreatedBy               int64        `json:"created_by"`
	VerifiedAt              *time.Time   `json:"verified_at,omitempty"`
}

type Shop struct {
	ID                        int64               `json:"id"`
	LegacyPlaceID             *int64              `json:"legacy_place_id,omitempty"`
	Name                      string              `json:"name"`
	RegionID                  int64               `json:"region_id"`
	Address                   string              `json:"address"`
	GeoLat                    float64             `json:"geo_lat"`
	GeoLng                    float64             `json:"geo_lng"`
	BusinessHours             string              `json:"business_hours"`
	PriceRange                string              `json:"price_range"`
	ShopType                  string              `json:"shop_type"`
	Status                    ShopStatus          `json:"status"`
	TouristRiskLevel          string              `json:"tourist_risk_level"`
	StabilityScore            float64             `json:"stability_score"`
	LastVerifiedAt            *time.Time          `json:"last_verified_at,omitempty"`
	CertificationStatus       CertificationStatus `json:"certification_status"`
	CertifiedUntil            *time.Time          `json:"certified_until,omitempty"`
	CanPublishOfficialUpdates bool                `json:"can_publish_official_updates"`
}

type FoodShop struct {
	ID                    int64          `json:"id"`
	FoodItemID            int64          `json:"food_item_id"`
	ShopID                int64          `json:"shop_id"`
	SignatureLevel        SignatureLevel `json:"signature_level"`
	SupplyType            SupplyType     `json:"supply_type"`
	CurrentSupplyStatus   SupplyStatus   `json:"current_supply_status"`
	LatestStatusSource    StatusSource   `json:"latest_status_source"`
	LatestStatusAt        time.Time      `json:"latest_status_at"`
	DishEvaluationSummary string         `json:"dish_evaluation_summary"`
	LocalityFit           string         `json:"locality_fit"`
	AuthenticityNote      string         `json:"authenticity_note"`
	RepeatVisitCount      int            `json:"repeat_visit_count"`
	EvidenceCount         int            `json:"evidence_count"`
	DisputeSummary        string         `json:"dispute_summary"`
	RiskTags              []string       `json:"risk_tags"`
}

type Hunter struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	HomeRegionID      int64   `json:"home_region_id"`
	Bio               string  `json:"bio"`
	TrustScore        float64 `json:"trust_score"`
	VerifiedRegions   []int64 `json:"verified_regions"`
	ContributionCount int     `json:"contribution_count"`
	DisclosureStatus  string  `json:"disclosure_status"`
}

type Evidence struct {
	ID              int64          `json:"id"`
	HunterID        int64          `json:"hunter_id"`
	FoodItemID      int64          `json:"food_item_id"`
	ShopID          int64          `json:"shop_id"`
	VisitedAt       time.Time      `json:"visited_at"`
	PostedAt        time.Time      `json:"posted_at"`
	Photos          []string       `json:"photos"`
	OrderedItems    []string       `json:"ordered_items"`
	PricePaid       string         `json:"price_paid"`
	Recommendation  Recommendation `json:"recommendation"`
	Reason          string         `json:"reason"`
	LocalityComment string         `json:"locality_comment"`
	TouristComment  string         `json:"tourist_comment"`
	StatusObserved  SupplyStatus   `json:"status_observed"`
	IsRepeatVisit   bool           `json:"is_repeat_visit"`
}

type SupplyStatusLog struct {
	ID         int64        `json:"id"`
	FoodShopID int64        `json:"food_shop_id"`
	Status     SupplyStatus `json:"status"`
	SourceType StatusSource `json:"source_type"`
	SourceID   int64        `json:"source_id"`
	Note       string       `json:"note"`
	CreatedAt  time.Time    `json:"created_at"`
	ValidUntil *time.Time   `json:"valid_until,omitempty"`
}

type SavedItem struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"user_id"`
	TargetType ProfileTargetType `json:"target_type"`
	TargetID   int64             `json:"target_id"`
	CreatedAt  time.Time         `json:"created_at"`
}

type Subscription struct {
	ID               int64             `json:"id"`
	UserID           int64             `json:"user_id"`
	SubscriptionType SubscriptionType  `json:"subscription_type"`
	TargetType       ProfileTargetType `json:"target_type"`
	TargetID         int64             `json:"target_id"`
	NotifyChannel    string            `json:"notify_channel"`
	Status           string            `json:"status"`
	CreatedAt        time.Time         `json:"created_at"`
}

type ShopCertification struct {
	ID        int64               `json:"id"`
	ShopID    int64               `json:"shop_id"`
	Status    CertificationStatus `json:"status"`
	FeePaid   float64             `json:"fee_paid"`
	PaymentID string              `json:"payment_id,omitempty"`
	StartedAt time.Time           `json:"started_at"`
	ExpiresAt time.Time           `json:"expires_at"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

type ShopUpdate struct {
	ID        int64     `json:"id"`
	ShopID    int64     `json:"shop_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DiscoveryLead struct {
	ID                 int64                           `json:"id"`
	RegionID           int64                           `json:"region_id"`
	LeadType           DiscoveryLeadType               `json:"lead_type"`
	FoodItemID         int64                           `json:"food_item_id,omitempty"`
	ShopID             int64                           `json:"shop_id,omitempty"`
	FoodShopID         int64                           `json:"food_shop_id,omitempty"`
	SourceType         DiscoveryLeadSourceType         `json:"source_type"`
	SourceID           int64                           `json:"source_id"`
	Title              string                          `json:"title"`
	Body               string                          `json:"body"`
	VerificationStatus DiscoveryLeadVerificationStatus `json:"verification_status"`
	HappenedAt         time.Time                       `json:"happened_at"`
	CreatedAt          time.Time                       `json:"created_at"`
}

type Catalog struct {
	Regions            []Region            `json:"regions"`
	FoodItems          []FoodItem          `json:"food_items"`
	Shops              []Shop              `json:"shops"`
	FoodShops          []FoodShop          `json:"food_shops"`
	Hunters            []Hunter            `json:"hunters"`
	Evidence           []Evidence          `json:"evidence"`
	SupplyStatusLogs   []SupplyStatusLog   `json:"supply_status_logs"`
	SavedItems         []SavedItem         `json:"saved_items"`
	Subscriptions      []Subscription      `json:"subscriptions"`
	ShopCertifications []ShopCertification `json:"shop_certifications"`
	ShopUpdates        []ShopUpdate        `json:"shop_updates"`
	DiscoveryLeads     []DiscoveryLead     `json:"discovery_leads"`
}
