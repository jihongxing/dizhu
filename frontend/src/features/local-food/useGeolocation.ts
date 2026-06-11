import { ref } from "vue";

export type GeoPoint = {
  lat: number;
  lng: number;
};

const STORAGE_KEY = "lf_user_geo";

// Beyond this distance from the nearest covered city, we stop recommending
// and tell the user there's no nearby coverage.
const NEAR_THRESHOLD_M = 80_000;

const userPosition = ref<GeoPoint | null>(loadStored());
const locating = ref(false);
const denied = ref(false);

function loadStored(): GeoPoint | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as GeoPoint;
    if (typeof parsed.lat === "number" && typeof parsed.lng === "number") {
      return parsed;
    }
  } catch {
    return null;
  }
  return null;
}

// Haversine great-circle distance in meters.
function distanceMeters(a: GeoPoint, b: GeoPoint): number {
  const R = 6371000;
  const toRad = (deg: number) => (deg * Math.PI) / 180;
  const dLat = toRad(b.lat - a.lat);
  const dLng = toRad(b.lng - a.lng);
  const lat1 = toRad(a.lat);
  const lat2 = toRad(b.lat);
  const h =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(lat1) * Math.cos(lat2) * Math.sin(dLng / 2) ** 2;
  return 2 * R * Math.asin(Math.sqrt(h));
}

function formatDistance(meters: number): string {
  if (meters < 950) {
    return `${Math.max(10, Math.round(meters / 10) * 10)} m`;
  }
  return `${(meters / 1000).toFixed(meters < 9500 ? 1 : 0)} km`;
}

export function useGeolocation() {
  function requestLocation() {
    if (!("geolocation" in navigator)) {
      denied.value = true;
      return;
    }
    locating.value = true;
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const point = {
          lat: pos.coords.latitude,
          lng: pos.coords.longitude
        };
        userPosition.value = point;
        denied.value = false;
        locating.value = false;
        try {
          localStorage.setItem(STORAGE_KEY, JSON.stringify(point));
        } catch {
          // ignore storage failures
        }
      },
      () => {
        denied.value = true;
        locating.value = false;
      },
      { enableHighAccuracy: false, timeout: 8000, maximumAge: 5 * 60 * 1000 }
    );
  }

  function distanceTo(point?: GeoPoint | null): number | null {
    if (!userPosition.value || !point || (!point.lat && !point.lng)) {
      return null;
    }
    return distanceMeters(userPosition.value, point);
  }

  function distanceLabel(point?: GeoPoint | null): string | null {
    const meters = distanceTo(point);
    return meters === null ? null : formatDistance(meters);
  }

  // Sort regions by distance from the user's current position (nearest first)
  // and flag whether the closest one is within reasonable coverage range.
  function rankRegionsByDistance<
    T extends { center_lat: number; center_lng: number }
  >(
    regions: T[]
  ): {
    ranked: T[];
    nearest: T | null;
    nearestMeters: number | null;
    withinCoverage: boolean;
  } {
    if (!userPosition.value) {
      return {
        ranked: regions,
        nearest: null,
        nearestMeters: null,
        withinCoverage: false
      };
    }
    const withDistance = regions.map((region) => ({
      region,
      meters: distanceTo({ lat: region.center_lat, lng: region.center_lng })
    }));
    withDistance.sort((a, b) => {
      if (a.meters === null) {
        return 1;
      }
      if (b.meters === null) {
        return -1;
      }
      return a.meters - b.meters;
    });
    const ranked = withDistance.map((entry) => entry.region);
    const nearestEntry = withDistance[0];
    const nearestMeters = nearestEntry?.meters ?? null;
    return {
      ranked,
      nearest: nearestMeters === null ? null : nearestEntry.region,
      nearestMeters,
      withinCoverage:
        nearestMeters !== null && nearestMeters <= NEAR_THRESHOLD_M
    };
  }

  return {
    userPosition,
    locating,
    denied,
    requestLocation,
    distanceTo,
    distanceLabel,
    rankRegionsByDistance
  };
}
