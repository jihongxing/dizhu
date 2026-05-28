export type ViewportItem = {
  place_id: number;
  place_name: string;
  category: string;
  city_code: string;
  district: string;
  lat: number;
  lng: number;
  status: string;
  verified: boolean;
  current_lord_nickname: string;
  current_guide_text: string;
  top_tags: string[];
};

export type ViewportResponse = {
  viewport: {
    min_lat: number;
    min_lng: number;
    max_lat: number;
    max_lng: number;
    zoom: number;
  };
  items: ViewportItem[];
};

export type PlaceDecisionFilters = {
  intent?: string;
  access?: string;
  trust?: string;
  scene?: string;
  budget?: string;
  audience?: string;
  sort?: string;
};

export type SearchItem = {
  place_id: number;
  place_name: string;
  category: string;
  city_code: string;
  district: string;
  status: string;
  distance_km: number;
  verified: boolean;
  image_url: string;
  list_note: string;
  current_lord_nickname: string;
  match_reason: string;
  highlight_tags: string[];
  budget_level: string;
  audience_tags: string[];
  language_support: string[];
};

export type SearchResponse = {
  total: number;
  page: number;
  page_size: number;
  items: SearchItem[];
  suggestions: SearchSuggestion[];
  did_you_mean?: string;
  empty_hints: SearchSuggestion[];
  recent_terms: SearchSuggestion[];
  hot_terms: SearchSuggestion[];
  parsed_terms: string[];
  search_scope: string;
  fallback_items: SearchItem[];
};

export type SearchSuggestion = {
  label: string;
  value: string;
  kind: string;
  reason?: string;
  count?: number;
};

export type PlaceDetailResponse = {
  place_id: number;
  slug: string;
  place_name: string;
  category: string;
  subcategory?: string;
  city_code: string;
  district: string;
  address_text: string;
  status: string;
  verified: boolean;
  distance_km: number;
  best_for: string[];
  times: string[];
  list_note: string;
  opening_hours: string;
  business_content: string;
  average_spend: string;
  signature_items: string[];
  menu_items: Array<{
    name: string;
    price: string;
    note?: string;
  }>;
  facilities: string[];
  language_support: string[];
  payment_options: string[];
  current_presence: number;
  current_lord: {
    user_id: number;
    nickname: string;
  };
  current_guide: {
    guide_id: number;
    guide_text: string;
  };
  images: Array<{
    image_id: number;
    url: string;
  }>;
  tags: Array<{
    tag_id: number;
    dimension: string;
    tag_name: string;
    status: string;
    net_score: number;
  }>;
  decision_profile: PlaceDecisionProfileSummary;
};

export type PlaceDecisionProfileSummary = {
  intent_tags: string[];
  access_tags: string[];
  scene_tags: string[];
  budget_level: string;
  audience_tags: string[];
  trust_scores: {
    consensus: number;
    freshness: number;
    dispute: number;
    verified_arrival: number;
    rising: number;
    veteran: number;
    low_dispute: number;
  };
  evidence: Record<
    string,
    {
      confidence: number;
      sources: Array<{
        type: string;
        field?: string;
        value?: string;
        tag?: string;
        net_score?: number;
      }>;
    }
  >;
  confidence: number;
  review_status: string;
  review_flags: string[];
  updated_at: string;
};

export type SavedPlaceStateResponse = {
  place_id: number;
  saved: boolean;
};

export type ArrivalCheckRequest = {
  lat: number;
  lng: number;
  accuracy: number;
  device_fingerprint: string;
  timestamp: string;
};

export type ArrivalCheckResponse = {
  place_id: number;
  arrival_type: string;
  distance_meters: number;
  risk_score: number;
  arrival_token: string;
  expires_in_seconds: number;
};

export type CreateTagRequest = {
  dimension: string;
  tag_name: string;
  arrival_token: string;
};

export type CreateTagResponse = {
  tag_id: number;
  status: string;
  support_weight_sum: number;
  objection_weight_sum: number;
};

export type TagActionRequest = {
  arrival_token: string;
  source?: string;
  reason_code?: string;
  note?: string;
};

export type TagActionResponse = {
  tag_id: number;
  action_type: string;
  weight_value: number;
  tag_net_score: number;
  tag_status: string;
};

export type CreateGuideRequest = {
  guide_text: string;
  arrival_token: string;
};

export type CreateGuideResponse = {
  guide_id?: number;
  guide_text?: string;
  status?: string;
};

export type ConsensusSummaryTag = {
  tag_id: number;
  dimension: string;
  tag_name: string;
  net_score: number;
  status: string;
};

export type ConsensusSummaryResponse = {
  place_id: number;
  current_lord?: {
    user_id: number;
    nickname: string;
    lord_score?: number;
  };
  current_lord_id?: number | null;
  current_lord_nickname?: string | null;
  current_guide?: {
    guide_id: number;
    guide_text: string;
  };
  current_guide_id?: number | null;
  current_guide_text?: string | null;
  top_tags: ConsensusSummaryTag[];
  tags?: ConsensusSummaryTag[];
  challenge_eligible?: boolean;
  can_challenge_lord?: boolean;
  user_weight?: number;
  arrival_context?: string;
  updated_at?: string | null;
};

export type ChallengeLordRequest = {
  arrival_token: string;
};

export type ChallengeLordResponse = {
  place_id: number;
  current_lord_id: number;
  challenger_id: number;
  current_lord_score: number;
  challenger_score: number;
  replace_threshold: number;
  replaced: boolean;
};
