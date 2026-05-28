export type ProfileSummaryResponse = {
  user_id: number;
  nickname: string;
  avatar_url?: string | null;
  bio?: string | null;
  city_code?: string | null;
  preferred_language?: string | null;
  arrival_count: number;
  lord_count: number;
  tag_count: number;
  saved_place_count: number;
  saved_count?: number;
  user_weight?: number;
};

export type ProfilePlaceListItem = {
  id: string;
  place_id: number | string;
  place_name: string;
  category?: string | null;
  district?: string | null;
  status?: string | null;
  verified?: boolean;
  image_url?: string | null;
  list_note?: string | null;
  current_lord_nickname?: string | null;
  current_guide_text?: string | null;
  recorded_at?: string | null;
  relation_label?: string | null;
};

export type UpdateProfilePreferencesRequest = {
  preferred_language: string;
};
