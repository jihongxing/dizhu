import { fetchJson } from "@/services/http";
import type {
  ProfilePlaceListItem,
  ProfileSummaryResponse,
  UpdateProfilePreferencesRequest
} from "@/entities/profile/types";

type RawProfileListResponse = {
  items?: unknown[];
  data?: unknown[];
};

function asRecord(value: unknown): Record<string, unknown> {
  return typeof value === "object" && value !== null
    ? (value as Record<string, unknown>)
    : {};
}

function readString(
  record: Record<string, unknown>,
  ...keys: string[]
): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === "string" && value.length > 0) {
      return value;
    }
  }
  return null;
}

function readNumber(
  record: Record<string, unknown>,
  ...keys: string[]
): number | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === "number" && Number.isFinite(value)) {
      return value;
    }
    if (typeof value === "string" && value.trim() !== "") {
      const parsed = Number(value);
      if (Number.isFinite(parsed)) {
        return parsed;
      }
    }
  }
  return null;
}

function readBoolean(
  record: Record<string, unknown>,
  ...keys: string[]
): boolean | undefined {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === "boolean") {
      return value;
    }
  }
  return undefined;
}

function normalizeProfileListItem(
  item: unknown,
  index: number
): ProfilePlaceListItem {
  const record = asRecord(item);
  const placeId =
    readNumber(record, "place_id") ??
    readString(record, "place_id", "slug") ??
    index;
  const itemId =
    readString(record, "id", "arrival_id", "lord_id", "saved_place_id") ??
    String(placeId);

  return {
    id: itemId,
    place_id: placeId,
    place_name:
      readString(record, "place_name", "name", "title") ?? `地点 ${placeId}`,
    category: readString(record, "category"),
    district: readString(record, "district"),
    status: readString(record, "status"),
    verified: readBoolean(record, "verified"),
    image_url: readString(record, "image_url", "cover_url", "thumbnail_url"),
    list_note: readString(record, "list_note", "note", "summary"),
    current_lord_nickname: readString(
      record,
      "current_lord_nickname",
      "lord_nickname"
    ),
    current_guide_text: readString(record, "current_guide_text", "guide_text"),
    recorded_at: readString(
      record,
      "arrived_at",
      "saved_at",
      "recorded_at",
      "created_at",
      "updated_at"
    ),
    relation_label: readString(record, "relation_label", "role_label")
  };
}

function normalizeProfileList(response: RawProfileListResponse) {
  const source = Array.isArray(response.items)
    ? response.items
    : Array.isArray(response.data)
      ? response.data
      : [];

  return source.map(normalizeProfileListItem);
}

export async function getProfileSummary() {
  return fetchJson<ProfileSummaryResponse>("/api/v1/profile/me");
}

export async function updateProfilePreferences(
  payload: UpdateProfilePreferencesRequest
) {
  return fetchJson<ProfileSummaryResponse>("/api/v1/profile/me", {
    method: "PATCH",
    body: JSON.stringify(payload)
  });
}

export async function getProfileArrivals() {
  const response = await fetchJson<RawProfileListResponse>(
    "/api/v1/profile/me/arrivals"
  );
  return normalizeProfileList(response);
}

export async function getProfileLords() {
  const response = await fetchJson<RawProfileListResponse>(
    "/api/v1/profile/me/lords"
  );
  return normalizeProfileList(response);
}

export async function getProfileSavedPlaces() {
  const response = await fetchJson<RawProfileListResponse>(
    "/api/v1/profile/me/saved-places"
  );
  return normalizeProfileList(response);
}
