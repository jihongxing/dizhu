export type RegionItem = {
  id: number;
  name: string;
  region_type: string;
  description: string;
  food_culture_summary: string;
  center_lat: number;
  center_lng: number;
};

export type RegionListResponse = {
  items: RegionItem[];
};

export type FoodItem = {
  id: number;
  name: string;
  region_id: number;
  category: string;
  season_start_month?: number;
  season_end_month?: number;
  best_months: number[];
  description: string;
  local_reason: string;
  common_misunderstandings: string[];
  status: string;
  verified_at?: string;
};

export type FoodListResponse = {
  items: FoodItem[];
};

export type SupplySummary = {
  available_count: number;
  coming_soon_count: number;
  sold_out_count: number;
  season_ended_count: number;
  primary_status: string;
  latest_status_at?: string;
};

export type ShopItem = {
  id: number;
  legacy_place_id?: number;
  name: string;
  region_id: number;
  address: string;
  geo_lat: number;
  geo_lng: number;
  business_hours: string;
  price_range: string;
  shop_type: string;
  status: string;
  tourist_risk_level: string;
  stability_score: number;
  last_verified_at?: string;
  certification_status: string;
  certified_until?: string;
  can_publish_official_updates: boolean;
};

export type HunterItem = {
  id: number;
  name: string;
  home_region_id: number;
  trust_score: number;
  disclosure_status: string;
};

export type EvidenceItem = {
  id: number;
  hunter: HunterItem;
  food_item_id: number;
  food_name: string;
  shop_id: number;
  shop_name: string;
  visited_at: string;
  posted_at: string;
  photos: string[];
  ordered_items: string[];
  price_paid: string;
  recommendation: string;
  reason: string;
  locality_comment: string;
  tourist_comment: string;
  status_observed: string;
  is_repeat_visit: boolean;
};

export type EvidenceListResponse = {
  items: EvidenceItem[];
};

export type DiscoveryLeadItem = {
  id: number;
  lead_type: string;
  region: RegionItem;
  food?: FoodItem;
  shop?: ShopItem;
  food_shop_id?: number;
  source_type: string;
  source_label: string;
  title: string;
  body: string;
  verification_status: string;
  happened_at: string;
  created_at: string;
  status?: string;
  recommendation?: string;
  evidence?: EvidenceItem;
};

export type DiscoveryLeadListResponse = {
  items: DiscoveryLeadItem[];
};

export type ShopCandidateItem = {
  food_shop_id: number;
  shop: ShopItem;
  signature_level: string;
  supply_type: string;
  current_supply_status: string;
  latest_status_source: string;
  latest_status_at: string;
  dish_evaluation_summary: string;
  locality_fit: string;
  authenticity_note: string;
  repeat_visit_count: number;
  evidence_count: number;
  dispute_summary: string;
  risk_tags: string[];
};

export type FoodShopItem = {
  food_shop_id: number;
  food: FoodItem;
  signature_level: string;
  supply_type: string;
  current_supply_status: string;
  latest_status_source: string;
  latest_status_at: string;
  dish_evaluation_summary: string;
  locality_fit: string;
  authenticity_note: string;
  repeat_visit_count: number;
  evidence_count: number;
  dispute_summary: string;
  risk_tags: string[];
};

export type FoodDetailResponse = FoodItem & {
  region: RegionItem;
  supply_summary: SupplySummary;
  shop_candidates: ShopCandidateItem[];
  recent_evidence: EvidenceItem[];
};

export type ShopListResponse = {
  items: ShopCandidateItem[];
};

export type ShopDetailResponse = ShopItem & {
  region: RegionItem;
  featured_foods: FoodShopItem[];
  recent_evidence: EvidenceItem[];
};

export type SearchResultItem = {
  type: "food_item" | "shop" | "region" | string;
  id: number;
  label: string;
  subtitle: string;
  region_id?: number;
  region_name?: string;
  status?: string;
  highlight_tags: string[];
};

export type LocalFoodSearchResponse = {
  query: string;
  total: number;
  items: SearchResultItem[];
};

export type CreateEvidenceRequest = {
  hunter_id: number;
  food_item_id: number;
  shop_id: number;
  visited_at: string;
  photos: string[];
  ordered_items: string[];
  price_paid: string;
  recommendation: "recommend" | "neutral" | "not_recommend";
  reason: string;
  locality_comment: string;
  tourist_comment: string;
  status_observed:
    | "available"
    | "coming_soon"
    | "sold_out_today"
    | "season_ended"
    | "temporarily_unavailable"
    | "unknown";
  is_repeat_visit: boolean;
};

export type CreateSupplyStatusLogRequest = {
  status: CreateEvidenceRequest["status_observed"];
  source_type: "hunter" | "shop_owner" | "platform_editor";
  source_id: number;
  note: string;
  valid_until?: string;
};

export type SupplyStatusLogItem = {
  id: number;
  food_shop_id: number;
  status: string;
  source_type: string;
  source_id: number;
  note: string;
  created_at: string;
  valid_until?: string;
};

export type LocalFoodTargetType = "food_item" | "shop" | "region";

export type SubscriptionType =
  | "food_supply_status"
  | "shop_updates"
  | "region_seasonal";

export type SavedItem = {
  id: number;
  target_type: LocalFoodTargetType;
  target_id: number;
  label: string;
  subtitle: string;
  status?: string;
  created_at: string;
};

export type SavedItemListResponse = {
  items: SavedItem[];
};

export type SaveItemRequest = {
  target_type: LocalFoodTargetType;
  target_id: number;
};

export type SavedItemState = {
  target_type: LocalFoodTargetType;
  target_id: number;
  saved: boolean;
};

export type SubscriptionItem = {
  id: number;
  subscription_type: SubscriptionType;
  target_type: LocalFoodTargetType;
  target_id: number;
  label: string;
  subtitle: string;
  notify_channel: string;
  status: string;
  created_at: string;
};

export type SubscriptionListResponse = {
  items: SubscriptionItem[];
};

export type CreateSubscriptionRequest = {
  subscription_type: SubscriptionType;
  target_type: LocalFoodTargetType;
  target_id: number;
  notify_channel?: string;
};

export type ShopCertificationItem = {
  id: number;
  shop_id: number;
  status: string;
  fee_paid: number;
  payment_id?: string;
  started_at: string;
  expires_at: string;
  created_at: string;
  updated_at: string;
};

export type CreateShopCertificationRequest = {
  payment_id?: string;
};

export type ShopUpdateItem = {
  id: number;
  shop_id: number;
  title: string;
  content: string;
  created_at: string;
  updated_at: string;
};

export type ShopUpdateListResponse = {
  items: ShopUpdateItem[];
};

export type CreateShopUpdateRequest = {
  title: string;
  content: string;
};
