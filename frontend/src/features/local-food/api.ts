import { fetchJson } from "@/services/http";
import type {
  CreateSubscriptionRequest,
  CreateEvidenceRequest,
  CreateShopCertificationRequest,
  CreateShopUpdateRequest,
  CreateSupplyStatusLogRequest,
  DiscoveryLeadListResponse,
  EvidenceListResponse,
  EvidenceItem,
  FoodDetailResponse,
  FoodListResponse,
  LocalFoodSearchResponse,
  LocalFoodTargetType,
  RegionItem,
  RegionListResponse,
  SaveItemRequest,
  SavedItemListResponse,
  SavedItemState,
  ShopCertificationItem,
  ShopDetailResponse,
  ShopListResponse,
  ShopUpdateItem,
  ShopUpdateListResponse,
  SubscriptionListResponse,
  SubscriptionItem,
  SupplyStatusLogItem
} from "@/entities/local-food/types";

export async function listRegions() {
  return fetchJson<RegionListResponse>("/api/v1/regions");
}

export async function getRegion(regionId: number | string) {
  return fetchJson<RegionItem>(`/api/v1/regions/${regionId}`);
}

export async function listRegionFoods(regionId: number | string) {
  return fetchJson<FoodListResponse>(`/api/v1/regions/${regionId}/foods`);
}

export async function getFoodDetail(foodId: number | string) {
  return fetchJson<FoodDetailResponse>(`/api/v1/foods/${foodId}`);
}

export async function listFoodShops(foodId: number | string) {
  return fetchJson<ShopListResponse>(`/api/v1/foods/${foodId}/shops`);
}

export async function getShopDetail(shopId: number | string) {
  return fetchJson<ShopDetailResponse>(`/api/v1/shops/${shopId}`);
}

export async function listShopEvidence(shopId: number | string) {
  return fetchJson<EvidenceListResponse>(`/api/v1/shops/${shopId}/evidence`);
}

export async function listRecentEvidence(limit = 20) {
  const params = new URLSearchParams({ limit: String(limit) });
  return fetchJson<EvidenceListResponse>(`/api/v1/evidence?${params}`);
}

export async function listDiscoveryLeads(options?: {
  regionId?: number | string;
  type?: string;
  limit?: number;
}) {
  const params = new URLSearchParams();
  if (options?.regionId) {
    params.set("region_id", String(options.regionId));
  }
  if (options?.type) {
    params.set("type", options.type);
  }
  if (options?.limit) {
    params.set("limit", String(options.limit));
  }
  const query = params.toString();
  return fetchJson<DiscoveryLeadListResponse>(
    `/api/v1/discover${query ? `?${query}` : ""}`
  );
}

export async function searchLocalFood(query: string) {
  const params = new URLSearchParams({
    scope: "local-food",
    q: query
  });
  return fetchJson<LocalFoodSearchResponse>(`/api/v1/search?${params}`);
}

export async function createEvidence(request: CreateEvidenceRequest) {
  return fetchJson<EvidenceItem>("/api/v1/evidence", {
    method: "POST",
    body: JSON.stringify(request)
  });
}

export async function createSupplyStatusLog(
  foodShopId: number | string,
  request: CreateSupplyStatusLogRequest
) {
  return fetchJson<SupplyStatusLogItem>(
    `/api/v1/food-shops/${foodShopId}/status-logs`,
    {
      method: "POST",
      body: JSON.stringify(request)
    }
  );
}

export async function listSavedItems() {
  return fetchJson<SavedItemListResponse>("/api/v1/profile/me/saved-items");
}

export async function saveItem(request: SaveItemRequest) {
  return fetchJson<SavedItemState>("/api/v1/profile/me/saved-items", {
    method: "POST",
    body: JSON.stringify(request)
  });
}

export async function getSavedItemState(
  targetType: LocalFoodTargetType,
  targetId: number | string
) {
  return fetchJson<SavedItemState>(
    `/api/v1/profile/me/saved-items/${targetType}/${targetId}`
  );
}

export async function unsaveItem(
  targetType: LocalFoodTargetType,
  targetId: number | string
) {
  return fetchJson<SavedItemState>(
    `/api/v1/profile/me/saved-items/${targetType}/${targetId}`,
    {
      method: "DELETE"
    }
  );
}

export async function listSubscriptions() {
  return fetchJson<SubscriptionListResponse>(
    "/api/v1/profile/me/subscriptions"
  );
}

export async function createSubscription(request: CreateSubscriptionRequest) {
  return fetchJson<SubscriptionItem>("/api/v1/profile/me/subscriptions", {
    method: "POST",
    body: JSON.stringify({
      notify_channel: "in_app",
      ...request
    })
  });
}

export async function getShopCertification(shopId: number | string) {
  return fetchJson<ShopCertificationItem>(
    `/api/v1/shops/${shopId}/certifications`
  );
}

export async function createShopCertification(
  shopId: number | string,
  request: CreateShopCertificationRequest
) {
  return fetchJson<ShopCertificationItem>(
    `/api/v1/shops/${shopId}/certifications`,
    {
      method: "POST",
      body: JSON.stringify(request)
    }
  );
}

export async function listShopUpdates(shopId: number | string) {
  return fetchJson<ShopUpdateListResponse>(`/api/v1/shops/${shopId}/updates`);
}

export async function createShopUpdate(
  shopId: number | string,
  request: CreateShopUpdateRequest
) {
  return fetchJson<ShopUpdateItem>(`/api/v1/shops/${shopId}/updates`, {
    method: "POST",
    body: JSON.stringify(request)
  });
}

export async function deleteSubscription(subscriptionId: number | string) {
  return fetchJson<{ subscription_id: number; deleted: boolean }>(
    `/api/v1/profile/me/subscriptions/${subscriptionId}`,
    {
      method: "DELETE"
    }
  );
}
