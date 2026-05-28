import { fetchJson } from "@/services/http";
import type {
  ArrivalCheckRequest,
  ArrivalCheckResponse,
  ChallengeLordRequest,
  ChallengeLordResponse,
  ConsensusSummaryResponse,
  CreateGuideRequest,
  CreateGuideResponse,
  CreateTagRequest,
  CreateTagResponse,
  PlaceDetailResponse,
  PlaceDecisionFilters,
  SavedPlaceStateResponse,
  SearchResponse,
  TagActionRequest,
  TagActionResponse,
  ViewportResponse
} from "@/entities/place/types";

export async function getViewportPlaces(
  category = "",
  cityCode = "shanghai",
  filters: PlaceDecisionFilters = {}
) {
  const params = new URLSearchParams({
    minLat: "31.15",
    minLng: "121.38",
    maxLat: "31.30",
    maxLng: "121.50",
    zoom: "13",
    cityCode
  });

  if (category) {
    params.set("category", category);
  }
  appendDecisionFilters(params, filters);

  return fetchJson<ViewportResponse>(
    `/api/v1/map/viewport?${params.toString()}`
  );
}

export async function searchPlaces(
  query: string,
  category = "",
  cityCode = "shanghai",
  filters: PlaceDecisionFilters = {}
) {
  const params = new URLSearchParams({
    q: query,
    cityCode,
    page: "1",
    pageSize: "20"
  });

  if (category) {
    params.set("category", category);
  }
  appendDecisionFilters(params, filters);

  return fetchJson<SearchResponse>(`/api/v1/search?${params.toString()}`);
}

function appendDecisionFilters(
  params: URLSearchParams,
  filters: PlaceDecisionFilters
) {
  for (const [key, value] of Object.entries(filters)) {
    if (value && value !== "all") {
      params.set(key, value);
    }
  }
}

export async function getPlaceDetail(placeId: string) {
  return fetchJson<PlaceDetailResponse>(`/api/v1/places/${placeId}`);
}

export async function getSavedPlaceState(placeId: string) {
  return fetchJson<SavedPlaceStateResponse>(
    `/api/v1/profile/me/saved-places/${placeId}`
  );
}

export async function savePlace(placeId: string) {
  return fetchJson<SavedPlaceStateResponse>(
    `/api/v1/profile/me/saved-places/${placeId}`,
    {
      method: "PUT"
    }
  );
}

export async function unsavePlace(placeId: string) {
  return fetchJson<SavedPlaceStateResponse>(
    `/api/v1/profile/me/saved-places/${placeId}`,
    {
      method: "DELETE"
    }
  );
}

export async function postArrivalCheck(
  placeId: string,
  payload: ArrivalCheckRequest
) {
  return fetchJson<ArrivalCheckResponse>(
    `/api/v1/places/${placeId}/arrival-check`,
    {
      method: "POST",
      body: JSON.stringify(payload)
    }
  );
}

export async function createTag(placeId: string, payload: CreateTagRequest) {
  return fetchJson<CreateTagResponse>(`/api/v1/places/${placeId}/tags`, {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function supportTag(
  placeId: string,
  tagId: number,
  payload: TagActionRequest
) {
  return fetchJson<TagActionResponse>(
    `/api/v1/places/${placeId}/tags/${tagId}/support`,
    {
      method: "POST",
      body: JSON.stringify(payload)
    }
  );
}

export async function objectTag(
  placeId: string,
  tagId: number,
  payload: TagActionRequest
) {
  return fetchJson<TagActionResponse>(
    `/api/v1/places/${placeId}/tags/${tagId}/object`,
    {
      method: "POST",
      body: JSON.stringify(payload)
    }
  );
}

export async function createGuide(
  placeId: string,
  payload: CreateGuideRequest
) {
  return fetchJson<CreateGuideResponse>(`/api/v1/places/${placeId}/guides`, {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function getConsensusSummary(placeId: string) {
  return fetchJson<ConsensusSummaryResponse>(
    `/api/v1/places/${placeId}/consensus-summary`
  );
}

export async function challengeLord(
  placeId: string,
  payload: ChallengeLordRequest
) {
  return fetchJson<ChallengeLordResponse>(
    `/api/v1/places/${placeId}/lord/challenge`,
    {
      method: "POST",
      body: JSON.stringify(payload)
    }
  );
}
