<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import { getViewportPlaces, postArrivalCheck } from "@/features/place/api";
import type { ViewportItem } from "@/entities/place/types";
import { useSessionStore } from "@/store/session";
import type { Map as MapLibreMap, Marker } from "maplibre-gl";

type MapMode = "heat" | "best-now" | "onsite";
type IntentFilter =
  | "all"
  | "now"
  | "stay"
  | "social"
  | "solo"
  | "photo"
  | "relax"
  | "route";
type AccessFilter =
  | "all"
  | "walk"
  | "nearby"
  | "metro"
  | "worth-trip"
  | "open"
  | "no-reservation";
type TrustFilter =
  | "all"
  | "high-consensus"
  | "verified"
  | "recent"
  | "low-dispute"
  | "fresh"
  | "veteran"
  | "rising";
type SceneFilter =
  | "all"
  | "quiet"
  | "lively"
  | "no-queue"
  | "low-crowd"
  | "seated"
  | "long-stay"
  | "chat"
  | "photo"
  | "rest";
type BudgetFilter = "all" | "free" | "low" | "mid" | "high";
type AudienceFilter =
  | "all"
  | "foreign-friendly"
  | "language-friendly"
  | "new-user-friendly";
type SortMode =
  | "consensus"
  | "best-now"
  | "distance"
  | "onsite"
  | "fresh"
  | "low-dispute";
type VerifyStatus = "idle" | "checking" | "success" | "error";
type DrawerView = "collapsed" | "list" | "detail";

const { t } = useI18n();
const router = useRouter();
const sessionStore = useSessionStore();

const mapContainer = ref<HTMLElement | null>(null);
let map: MapLibreMap | null = null;
let markers: Marker[] = [];
let maplibreModule: typeof import("maplibre-gl") | null = null;
let maplibreLoader: Promise<typeof import("maplibre-gl")> | null = null;

const category = ref("EAT");
const mapMode = ref<MapMode>("heat");
const items = ref<ViewportItem[]>([]);
const selectedPlaceId = ref<number | null>(null);
const loading = ref(false);
const viewportError = ref<string | null>(null);
const mapError = ref<string | null>(null);
const mapBooting = ref(false);

const filterOpen = ref(false);
const verifyOpen = ref(false);
const drawerView = ref<DrawerView>("collapsed");
const selectedIntent = ref<IntentFilter>("all");
const selectedAccess = ref<AccessFilter>("all");
const selectedTrust = ref<TrustFilter>("all");
const selectedScene = ref<SceneFilter>("all");
const selectedBudget = ref<BudgetFilter>("all");
const selectedAudience = ref<AudienceFilter>("all");
const selectedSort = ref<SortMode>("consensus");

const verifyStatus = ref<VerifyStatus>("idle");
const verifyError = ref<string | null>(null);
const verifying = ref(false);

const categoryOptions = computed<
  Array<{ value: string; label: string; icon: IconName }>
>(() => [
  { value: "EAT", label: t("home.categoryEat"), icon: "eat" },
  { value: "PLAY", label: t("home.categoryPlay"), icon: "play" },
  { value: "SHOOT", label: t("home.categoryShoot"), icon: "shoot" },
  { value: "REST", label: t("home.categoryRest"), icon: "rest" }
]);

const mapModes = computed(() => [
  {
    value: "heat",
    label: t("home.mapModeHeat"),
    note: t("home.mapModeHeatNote")
  },
  {
    value: "best-now",
    label: t("home.mapModeBestNow"),
    note: t("home.mapModeBestNowNote")
  },
  {
    value: "onsite",
    label: t("home.mapModeOnsite"),
    note: t("home.mapModeOnsiteNote")
  }
]);

const intentOptions = computed(() => [
  { value: "now", label: t("home.intentNow") },
  { value: "stay", label: t("home.intentStay") },
  { value: "social", label: t("home.intentSocial") },
  { value: "solo", label: t("home.intentSolo") },
  { value: "photo", label: t("home.intentPhoto") },
  { value: "relax", label: t("home.intentRelax") },
  { value: "route", label: t("home.intentRoute") }
]);

const accessOptions = computed(() => [
  { value: "walk", label: t("home.accessWalk") },
  { value: "nearby", label: t("home.accessNearby") },
  { value: "metro", label: t("home.accessMetro") },
  { value: "worth-trip", label: t("home.accessWorthTrip") },
  { value: "open", label: t("home.accessOpen") },
  { value: "no-reservation", label: t("home.accessNoReservation") }
]);

const trustOptions = computed(() => [
  { value: "high-consensus", label: t("home.trustHighConsensus") },
  { value: "verified", label: t("home.trustVerified") },
  { value: "recent", label: t("home.trustRecent") },
  { value: "low-dispute", label: t("home.trustLowDispute") },
  { value: "fresh", label: t("home.trustFresh") },
  { value: "veteran", label: t("home.trustVeteran") },
  { value: "rising", label: t("home.trustRising") }
]);

const sceneOptions = computed(() => [
  { value: "quiet", label: t("home.sceneQuiet") },
  { value: "lively", label: t("home.sceneLively") },
  { value: "no-queue", label: t("home.sceneNoQueue") },
  { value: "low-crowd", label: t("home.sceneLowCrowd") },
  { value: "seated", label: t("home.sceneSeated") },
  { value: "long-stay", label: t("home.sceneLongStay") },
  { value: "chat", label: t("home.sceneChat") },
  { value: "photo", label: t("home.scenePhoto") },
  { value: "rest", label: t("home.sceneRest") }
]);

const budgetOptions = computed(() => [
  { value: "free", label: t("home.budgetFree") },
  { value: "low", label: t("home.budgetLow") },
  { value: "mid", label: t("home.budgetMid") },
  { value: "high", label: t("home.budgetHigh") }
]);

const audienceOptions = computed(() => [
  { value: "foreign-friendly", label: t("home.audienceForeign") },
  { value: "language-friendly", label: t("home.audienceLanguage") },
  { value: "new-user-friendly", label: t("home.audienceNewUser") }
]);

const sortOptions = computed(() => [
  { value: "consensus", label: t("home.sortConsensus") },
  { value: "best-now", label: t("home.sortBestNow") },
  { value: "distance", label: t("home.sortDistance") },
  { value: "onsite", label: t("home.sortOnsite") },
  { value: "fresh", label: t("home.sortFresh") },
  { value: "low-dispute", label: t("home.sortLowDispute") }
]);

const activeMode = computed(
  () =>
    mapModes.value.find((item) => item.value === mapMode.value) ??
    mapModes.value[0]
);

const verifiedCount = computed(
  () => items.value.filter((item) => item.verified).length
);

const activeFilterCount = computed(() => {
  let count = 0;
  if (selectedIntent.value !== "all") {
    count += 1;
  }
  if (selectedAccess.value !== "all") {
    count += 1;
  }
  if (selectedTrust.value !== "all") {
    count += 1;
  }
  if (selectedScene.value !== "all") {
    count += 1;
  }
  if (selectedBudget.value !== "all") {
    count += 1;
  }
  if (selectedAudience.value !== "all") {
    count += 1;
  }
  if (selectedSort.value !== "consensus") {
    count += 1;
  }
  return count;
});

function getConsensusScore(item: ViewportItem) {
  return 70 + item.top_tags.length * 4 + (item.place_id % 19);
}

function getDistanceLabel(item: ViewportItem) {
  const value = (item.place_id % 4) * 0.2 + 0.2;
  return `${value.toFixed(1)}km`;
}

function getMarkerMeta(item: ViewportItem) {
  if (mapMode.value === "onsite") {
    return item.verified ? t("common.verified") : t("home.verifyStartAction");
  }
  if (mapMode.value === "best-now") {
    return `${getDistanceLabel(item)} · ${item.district}`;
  }
  return `${getConsensusScore(item)} ${t("place.consensusScore")}`;
}

const filteredItems = computed(() => items.value);

const drawerItems = computed(() => filteredItems.value.slice(0, 5));

const selectedPlace = computed(
  () =>
    filteredItems.value.find(
      (item) => item.place_id === selectedPlaceId.value
    ) ?? null
);

const activeDrawerView = computed<DrawerView>(() =>
  drawerView.value === "detail" && selectedPlace.value
    ? "detail"
    : drawerView.value === "list"
      ? "list"
      : "collapsed"
);

const selectedArrivalContext = computed(() => {
  if (!selectedPlace.value) {
    return null;
  }
  return sessionStore.getArrivalContext(String(selectedPlace.value.place_id));
});

const quickSummary = computed(() => {
  const chunks: string[] = [];
  pushSelectedLabel(chunks, intentOptions.value, selectedIntent.value);
  pushSelectedLabel(chunks, accessOptions.value, selectedAccess.value);
  pushSelectedLabel(chunks, trustOptions.value, selectedTrust.value);
  pushSelectedLabel(chunks, sceneOptions.value, selectedScene.value);
  pushSelectedLabel(chunks, budgetOptions.value, selectedBudget.value);
  pushSelectedLabel(chunks, audienceOptions.value, selectedAudience.value);
  return chunks.join(" · ") || activeMode.value.note;
});

const decisionFilters = computed(() => ({
  intent: selectedIntent.value,
  access: selectedAccess.value,
  trust: selectedTrust.value,
  scene: selectedScene.value,
  budget: selectedBudget.value,
  audience: selectedAudience.value,
  sort: selectedSort.value
}));

function pushSelectedLabel(
  chunks: string[],
  options: Array<{ value: string; label: string }>,
  selected: string
) {
  if (selected === "all") {
    return;
  }
  const label = options.find((item) => item.value === selected)?.label;
  if (label) {
    chunks.push(label);
  }
}

const verifySteps = computed(() => {
  if (verifyStatus.value === "success") {
    return [
      {
        label: t("home.verifyPermission"),
        note: t("home.verifyPermissionOk"),
        state: "done"
      },
      {
        label: t("home.verifyDevice"),
        note: t("home.verifyDeviceOk"),
        state: "done"
      },
      {
        label: t("home.verifyDistance"),
        note: t("home.verifyDistanceOk"),
        state: "done"
      }
    ];
  }

  if (verifyStatus.value === "checking") {
    return [
      {
        label: t("home.verifyPermission"),
        note: t("home.verifyPermissionChecking"),
        state: "done"
      },
      {
        label: t("home.verifyDevice"),
        note: t("home.verifyDeviceChecking"),
        state: "active"
      },
      {
        label: t("home.verifyDistance"),
        note: t("home.verifyDistanceChecking"),
        state: "pending"
      }
    ];
  }

  if (verifyStatus.value === "error") {
    return [
      {
        label: t("home.verifyPermission"),
        note: t("home.verifyPermissionOk"),
        state: "done"
      },
      {
        label: t("home.verifyDevice"),
        note: t("home.verifyErrorFallback"),
        state: "active"
      },
      {
        label: t("home.verifyDistance"),
        note: verifyError.value ?? t("home.verifyDistanceIdle"),
        state: "pending"
      }
    ];
  }

  return [
    {
      label: t("home.verifyPermission"),
      note: t("home.verifyPermissionIdle"),
      state: "pending"
    },
    {
      label: t("home.verifyDevice"),
      note: t("home.verifyDeviceIdle"),
      state: "pending"
    },
    {
      label: t("home.verifyDistance"),
      note: t("home.verifyDistanceIdle"),
      state: "pending"
    }
  ];
});

function clearMarkers() {
  for (const marker of markers) {
    marker.remove();
  }
  markers = [];
}

function focusPlace(item: ViewportItem, zoomFloor = 12.6) {
  map?.easeTo({
    center: [item.lng, item.lat],
    zoom: Math.max(map?.getZoom() ?? zoomFloor, zoomFloor),
    duration: 550
  });
}

function expandRecommendedList() {
  drawerView.value = "list";
}

function collapseDrawer() {
  drawerView.value = "collapsed";
}

function showRecommendedList() {
  drawerView.value = "list";
}

function openPlacePreview(item: ViewportItem) {
  selectedPlaceId.value = item.place_id;
  drawerView.value = "detail";
  focusPlace(item);
}

function openPlaceDetail(item: ViewportItem) {
  void router.push(`/places/${item.place_id}`);
}

async function loadMapLibrary() {
  if (maplibreModule) {
    return maplibreModule;
  }

  if (!maplibreLoader) {
    maplibreLoader = Promise.all([
      import("maplibre-gl"),
      import("maplibre-gl/dist/maplibre-gl.css")
    ]).then(([module]) => {
      maplibreModule = module;
      return module;
    });
  }

  return maplibreLoader;
}

function updateMarkers() {
  if (!map || !maplibreModule) {
    return;
  }

  clearMarkers();

  for (const item of filteredItems.value) {
    const markerEl = document.createElement("button");
    markerEl.type = "button";
    markerEl.className = "map-marker";
    if (selectedPlaceId.value === item.place_id) {
      markerEl.classList.add("map-marker--active");
    }

    const dot = document.createElement("span");
    dot.className = "map-marker__dot";
    markerEl.appendChild(dot);

    const label = document.createElement("span");
    label.className = "map-marker__label";
    label.textContent =
      mapMode.value === "heat"
        ? String(getConsensusScore(item))
        : item.place_name;
    markerEl.appendChild(label);

    const meta = document.createElement("span");
    meta.className = "map-marker__meta";
    meta.textContent = getMarkerMeta(item);
    markerEl.appendChild(meta);

    markerEl.addEventListener("click", () => {
      openPlacePreview(item);
    });

    const marker = new maplibreModule.Marker({
      element: markerEl,
      anchor: "center"
    })
      .setLngLat([item.lng, item.lat])
      .addTo(map);

    markers.push(marker);
  }
}

async function initMap() {
  if (!mapContainer.value || map) {
    return;
  }

  mapBooting.value = true;
  mapError.value = null;

  try {
    const maplibre = await loadMapLibrary();
    if (!mapContainer.value || map) {
      mapBooting.value = false;
      return;
    }

    map = new maplibre.Map({
      container: mapContainer.value,
      style: {
        version: 8,
        sources: {
          osm: {
            type: "raster",
            tiles: ["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
            tileSize: 256,
            attribution: "© OpenStreetMap contributors"
          }
        },
        layers: [
          {
            id: "background",
            type: "background",
            paint: {
              "background-color": "#121212"
            }
          },
          {
            id: "osm",
            type: "raster",
            source: "osm",
            paint: {
              "raster-opacity": 0.86,
              "raster-saturation": -0.45,
              "raster-contrast": 0.18,
              "raster-brightness-min": 0.12,
              "raster-brightness-max": 0.92
            }
          }
        ]
      },
      center: [121.47, 31.23],
      zoom: 10.8,
      attributionControl: false,
      dragRotate: false,
      touchZoomRotate: true,
      pitchWithRotate: false
    });

    map.addControl(
      new maplibre.NavigationControl({ showCompass: false }),
      "bottom-right"
    );

    map.on("load", () => {
      mapBooting.value = false;
      updateMarkers();
    });

    map.on("error", () => {
      mapBooting.value = false;
    });
  } catch (error) {
    mapBooting.value = false;
    mapError.value =
      error instanceof Error ? error.message : t("home.loadError");
  }
}

async function loadViewport() {
  loading.value = true;
  viewportError.value = null;

  try {
    const response = await getViewportPlaces(
      category.value,
      "shanghai",
      decisionFilters.value
    );
    items.value = response.items;
  } catch (error) {
    viewportError.value =
      error instanceof Error ? error.message : t("home.loadError");
  } finally {
    loading.value = false;
  }
}

function applyQuery() {
  void router.push("/search");
}

function focusSelectedPlace() {
  if (!selectedPlace.value) {
    const firstRecommended = drawerItems.value[0];
    if (firstRecommended) {
      openPlacePreview(firstRecommended);
    }
    return;
  }

  drawerView.value = "detail";
  focusPlace(selectedPlace.value, 13.2);
}

function focusCityCenter() {
  if (!map) {
    return;
  }

  map.easeTo({
    center: [121.47, 31.23],
    zoom: 10.8,
    duration: 700
  });
}

function resetFilters() {
  selectedIntent.value = "all";
  selectedAccess.value = "all";
  selectedTrust.value = "all";
  selectedScene.value = "all";
  selectedBudget.value = "all";
  selectedAudience.value = "all";
  selectedSort.value = "consensus";
}

function openVerify() {
  if (!selectedPlace.value) {
    return;
  }
  verifyStatus.value = selectedArrivalContext.value ? "success" : "idle";
  verifyError.value = null;
  verifyOpen.value = true;
}

async function resolveArrivalCoordinates(place: ViewportItem) {
  if (
    typeof navigator === "undefined" ||
    !("geolocation" in navigator) ||
    typeof navigator.geolocation.getCurrentPosition !== "function"
  ) {
    return { lat: place.lat, lng: place.lng, accuracy: 30 };
  }

  return await new Promise<{ lat: number; lng: number; accuracy: number }>(
    (resolve) => {
      navigator.geolocation.getCurrentPosition(
        (position) => {
          resolve({
            lat: position.coords.latitude,
            lng: position.coords.longitude,
            accuracy: position.coords.accuracy || 25
          });
        },
        () => {
          resolve({ lat: place.lat, lng: place.lng, accuracy: 30 });
        },
        {
          enableHighAccuracy: true,
          timeout: 4000,
          maximumAge: 0
        }
      );
    }
  );
}

async function startArrivalVerification() {
  if (!selectedPlace.value) {
    return;
  }

  verifying.value = true;
  verifyStatus.value = "checking";
  verifyError.value = null;

  try {
    const coords = await resolveArrivalCoordinates(selectedPlace.value);
    const response = await postArrivalCheck(
      String(selectedPlace.value.place_id),
      {
        lat: coords.lat,
        lng: coords.lng,
        accuracy: coords.accuracy,
        device_fingerprint:
          typeof navigator === "undefined"
            ? "web-preview"
            : `web-preview-${navigator.language}`,
        timestamp: new Date().toISOString()
      }
    );

    sessionStore.setArrivalContext(
      String(selectedPlace.value.place_id),
      response
    );
    verifyStatus.value = "success";
  } catch (error) {
    verifyStatus.value = "error";
    verifyError.value =
      error instanceof Error ? error.message : t("home.verifyActionFailed");
  } finally {
    verifying.value = false;
  }
}

watch(category, () => {
  selectedPlaceId.value = null;
  drawerView.value = "list";
  void loadViewport();
});

watch(
  decisionFilters,
  () => {
    selectedPlaceId.value = null;
    drawerView.value = "collapsed";
    void loadViewport();
  },
  { deep: true }
);

watch(filteredItems, (next) => {
  if (!next.length) {
    selectedPlaceId.value = null;
    drawerView.value = "collapsed";
  } else if (!next.some((item) => item.place_id === selectedPlaceId.value)) {
    selectedPlaceId.value = null;
    drawerView.value = "collapsed";
  }

  updateMarkers();
});

watch(selectedPlaceId, () => {
  updateMarkers();
});

watch(mapMode, () => {
  updateMarkers();
});

onMounted(() => {
  void initMap();
  void loadViewport();
});

onBeforeUnmount(() => {
  clearMarkers();
  map?.remove();
  map = null;
});
</script>

<template>
  <section class="map-page">
    <div class="map-searchbar">
      <button type="button" class="map-searchbar__field" @click="applyQuery">
        <span class="map-searchbar__icon">
          <AppIcon name="search" :size="18" />
        </span>
        <span>{{ t("home.searchPlaceholder") }}</span>
      </button>
      <button
        type="button"
        class="map-searchbar__filter"
        :aria-label="t('home.filterTitle')"
        @click="filterOpen = true"
      >
        <AppIcon name="filter" :size="18" />
      </button>
    </div>

    <div class="map-categories">
      <button
        v-for="option in categoryOptions"
        :key="option.value"
        type="button"
        class="map-category-chip"
        :class="{ 'map-category-chip--active': category === option.value }"
        @click="category = option.value"
      >
        <span class="map-category-chip__icon">
          <AppIcon :name="option.icon" :size="18" />
        </span>
        <span>{{ option.label }}</span>
      </button>
    </div>

    <div class="map-mode-switch">
      <button
        v-for="mode in mapModes"
        :key="mode.value"
        type="button"
        class="map-mode-switch__item"
        :class="{ 'map-mode-switch__item--active': mapMode === mode.value }"
        @click="mapMode = mode.value as MapMode"
      >
        {{ mode.label }}
      </button>
    </div>

    <section class="map-stage-live">
      <div ref="mapContainer" class="map-stage-live__canvas"></div>
      <div class="map-stage-live__scrim"></div>

      <div
        v-if="mapError || viewportError"
        class="map-canvas__status map-canvas__status--error"
      >
        {{ mapError ?? viewportError }}
      </div>
      <div v-else-if="loading || mapBooting" class="map-canvas__status">
        {{ loading ? t("home.loadingViewport") : t("common.loading") }}
      </div>

      <div v-if="!mapError && !viewportError" class="map-stage-live__hud">
        <div class="map-hud-pill map-hud-pill--mode">
          <strong>{{ activeMode.label }}</strong>
          <span>{{ activeMode.note }}</span>
        </div>
        <div class="map-hud-pill">
          <strong>{{ filteredItems.length }}</strong>
          <span>{{ t("home.resultCountUnit") }}</span>
        </div>
        <div class="map-hud-pill">
          <strong>{{ verifiedCount }}</strong>
          <span>{{ t("common.verified") }}</span>
        </div>
      </div>

      <div class="map-side-actions">
        <button
          type="button"
          class="map-side-actions__item"
          :class="{ 'map-side-actions__item--active': activeFilterCount > 0 }"
          :aria-label="t('home.filterTitle')"
          @click="filterOpen = true"
        >
          <AppIcon name="filter" :size="18" />
          <small v-if="activeFilterCount">{{ activeFilterCount }}</small>
        </button>
        <button
          type="button"
          class="map-side-actions__item"
          :aria-label="t('home.verifyTitle')"
          @click="focusSelectedPlace"
        >
          <AppIcon name="locate" :size="18" />
        </button>
        <button
          type="button"
          class="map-side-actions__item"
          :aria-label="t('nav.map')"
          @click="focusCityCenter"
        >
          <AppIcon name="target" :size="18" />
        </button>
      </div>

      <article
        v-if="activeDrawerView === 'collapsed'"
        class="map-bottom-card map-bottom-card--collapsed"
      >
        <button
          type="button"
          class="map-bottom-card__collapsed-button"
          @click="expandRecommendedList"
        >
          <div class="map-bottom-card__handle"></div>
          <div class="map-bottom-card__collapsed-top">
            <div class="map-bottom-card__collapsed-title-group">
              <strong>{{ activeMode.label }}</strong>
              <div class="map-bottom-card__collapsed-meta">
                <span class="status-pill">
                  {{ filteredItems.length }} {{ t("home.resultCountUnit") }}
                </span>
                <span class="status-pill">
                  {{ verifiedCount }} {{ t("common.verified") }}
                </span>
              </div>
            </div>
            <span class="map-bottom-card__collapsed-indicator">
              <AppIcon name="chevron-right" :size="16" />
            </span>
          </div>
          <p
            v-if="activeFilterCount > 0"
            class="map-bottom-card__collapsed-summary"
          >
            {{ quickSummary }}
          </p>
          <div v-if="drawerItems.length" class="map-bottom-card__peek-row">
            <span
              v-for="item in drawerItems.slice(0, 2)"
              :key="item.place_id"
              class="map-bottom-card__peek-chip"
            >
              {{ item.place_name }}
            </span>
          </div>
        </button>
      </article>

      <article
        v-else-if="activeDrawerView === 'list'"
        class="map-bottom-card map-bottom-card--list"
      >
        <div class="map-bottom-card__handle"></div>
        <div class="map-bottom-card__list-head">
          <div>
            <p class="eyebrow">{{ activeMode.label }}</p>
            <h3>{{ t("home.sectionsTitle") }}</h3>
          </div>
          <div class="map-bottom-card__head-actions">
            <span class="status-pill">
              {{ filteredItems.length }} {{ t("home.resultCountUnit") }}
            </span>
            <button
              type="button"
              class="map-bottom-card__icon-button"
              :aria-label="t('common.close')"
              @click="collapseDrawer"
            >
              <AppIcon name="close" :size="16" />
            </button>
          </div>
        </div>
        <p class="map-bottom-card__list-summary">{{ quickSummary }}</p>
        <div class="map-bottom-card__list-pills">
          <span class="status-pill">{{ activeMode.note }}</span>
          <span class="status-pill">
            {{ verifiedCount }} {{ t("common.verified") }}
          </span>
        </div>

        <div v-if="drawerItems.length" class="map-bottom-card__list">
          <button
            v-for="(item, index) in drawerItems"
            :key="item.place_id"
            type="button"
            class="map-list-item"
            @click="openPlaceDetail(item)"
          >
            <span class="map-list-item__rank">{{ index + 1 }}</span>
            <div class="map-list-item__body">
              <div class="map-list-item__top">
                <strong>{{ item.place_name }}</strong>
                <span>{{ getDistanceLabel(item) }}</span>
              </div>
              <p>{{ item.current_guide_text }}</p>
              <div class="map-list-item__meta">
                <span>{{ item.district }}</span>
                <span v-if="item.verified" class="map-list-item__badge">
                  {{ t("common.verified") }}
                </span>
              </div>
            </div>
            <span class="map-list-item__chevron">
              <AppIcon name="chevron-right" :size="16" />
            </span>
          </button>
        </div>
        <div v-else class="empty-state">
          <p>{{ t("home.emptyFiltered") }}</p>
        </div>
      </article>

      <article
        v-else-if="selectedPlace"
        class="map-bottom-card map-bottom-card--detail"
      >
        <div class="map-bottom-card__handle"></div>
        <div class="map-bottom-card__return">
          <div class="map-bottom-card__head-actions">
            <button
              type="button"
              class="map-bottom-card__back"
              :aria-label="t('common.back')"
              @click="showRecommendedList"
            >
              <AppIcon name="arrow-left" :size="16" />
              <span>{{ t("common.back") }}</span>
            </button>
            <button
              type="button"
              class="map-bottom-card__icon-button"
              :aria-label="t('common.close')"
              @click="collapseDrawer"
            >
              <AppIcon name="close" :size="16" />
            </button>
          </div>
          <span>{{ quickSummary }}</span>
        </div>
        <div class="map-bottom-card__head">
          <div class="map-bottom-card__thumb">
            <span v-if="selectedPlace.verified" class="map-badge">{{
              t("common.verified")
            }}</span>
          </div>
          <div class="map-bottom-card__content">
            <div class="map-bottom-card__meta">
              <span>{{ activeMode.label }}</span>
              <span>{{ getDistanceLabel(selectedPlace) }}</span>
            </div>
            <RouterLink
              :to="`/places/${selectedPlace.place_id}`"
              class="map-bottom-card__title"
            >
              {{ selectedPlace.place_name }}
            </RouterLink>
            <p class="map-bottom-card__copy">
              {{ selectedPlace.current_guide_text }}
            </p>
          </div>
          <button
            type="button"
            class="map-bottom-card__verify"
            :aria-label="t('home.verifyTitle')"
            @click="openVerify"
          >
            <AppIcon name="verify" :size="22" />
          </button>
        </div>

        <div class="map-bottom-card__footer">
          <span>{{ activeMode.note }}</span>
          <span>{{ selectedPlace.district }}</span>
        </div>
      </article>
    </section>

    <div
      v-if="filterOpen"
      class="overlay-shell overlay-shell--map"
      @click.self="filterOpen = false"
    >
      <section class="overlay-card overlay-card--sheet">
        <div class="overlay-grab"></div>
        <div class="overlay-head">
          <div>
            <p class="eyebrow">{{ t("home.filterEyebrow") }}</p>
            <h3>{{ t("home.filterTitle") }}</h3>
          </div>
          <button
            type="button"
            class="overlay-close"
            :aria-label="t('common.close')"
            @click="filterOpen = false"
          >
            <AppIcon name="close" :size="18" />
          </button>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterIntentTitle") }}</strong>
          <div class="choice-grid choice-grid--triple">
            <button
              v-for="option in intentOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{
                'choice-pill--active': selectedIntent === option.value
              }"
              @click="selectedIntent = option.value as IntentFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterAccessTitle") }}</strong>
          <div class="choice-grid choice-grid--triple">
            <button
              v-for="option in accessOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{
                'choice-pill--active': selectedAccess === option.value
              }"
              @click="selectedAccess = option.value as AccessFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterTrustTitle") }}</strong>
          <div class="choice-grid choice-grid--triple">
            <button
              v-for="option in trustOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{ 'choice-pill--active': selectedTrust === option.value }"
              @click="selectedTrust = option.value as TrustFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterSceneTitle") }}</strong>
          <div class="choice-grid choice-grid--triple">
            <button
              v-for="option in sceneOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{ 'choice-pill--active': selectedScene === option.value }"
              @click="selectedScene = option.value as SceneFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterBudgetTitle") }}</strong>
          <div class="choice-grid">
            <button
              v-for="option in budgetOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{
                'choice-pill--active': selectedBudget === option.value
              }"
              @click="selectedBudget = option.value as BudgetFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterAudienceTitle") }}</strong>
          <div class="choice-grid">
            <button
              v-for="option in audienceOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{
                'choice-pill--active': selectedAudience === option.value
              }"
              @click="selectedAudience = option.value as AudienceFilter"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-group">
          <strong>{{ t("home.filterSortTitle") }}</strong>
          <div class="choice-grid">
            <button
              v-for="option in sortOptions"
              :key="option.value"
              type="button"
              class="choice-pill"
              :class="{ 'choice-pill--active': selectedSort === option.value }"
              @click="selectedSort = option.value as SortMode"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="overlay-actions overlay-actions--sheet">
          <button
            type="button"
            class="button button--ghost"
            @click="resetFilters"
          >
            {{ t("home.filterReset") }}
          </button>
          <button
            type="button"
            class="button button--primary-emerald"
            @click="filterOpen = false"
          >
            {{ t("home.filterApply") }}
          </button>
        </div>
      </section>
    </div>

    <div
      v-if="verifyOpen && selectedPlace"
      class="overlay-shell overlay-shell--map"
      @click.self="verifyOpen = false"
    >
      <section
        class="overlay-card overlay-card--sheet overlay-card--verify-stitch"
      >
        <div class="overlay-grab"></div>
        <div class="overlay-head">
          <div>
            <h3>{{ t("home.verifyTitle") }}</h3>
          </div>
          <button
            type="button"
            class="overlay-close"
            :aria-label="t('common.close')"
            @click="verifyOpen = false"
          >
            <AppIcon name="close" :size="18" />
          </button>
        </div>

        <div class="verify-place-card">
          <div class="verify-place-card__icon">
            <AppIcon name="locate" :size="18" />
          </div>
          <div>
            <strong>{{ selectedPlace.place_name }}</strong>
            <p>{{ selectedPlace.district }}</p>
          </div>
        </div>

        <p class="verify-copy">{{ t("home.verifySubtitle") }}</p>

        <div class="verify-step-stack">
          <article
            v-for="step in verifySteps"
            :key="step.label"
            class="verify-step-row"
            :class="{
              'verify-step-row--active': step.state === 'active',
              'verify-step-row--done': step.state === 'done'
            }"
          >
            <span class="verify-step-row__dot"></span>
            <div>
              <strong>{{ step.label }}</strong>
              <p>{{ step.note }}</p>
            </div>
          </article>
        </div>

        <div class="verify-note">
          <span>✺</span>
          <span>
            {{
              selectedArrivalContext
                ? `${t("home.verifyReady")} · ${Math.round(selectedArrivalContext.distance_meters)}m`
                : t("common.verifiedUsersHint")
            }}
          </span>
        </div>

        <div class="overlay-actions overlay-actions--stack">
          <button
            type="button"
            class="button button--primary-emerald"
            :disabled="verifying"
            @click="startArrivalVerification"
          >
            {{ verifying ? t("place.verifying") : t("home.verifyStartAction") }}
          </button>
          <button
            type="button"
            class="button button--ghost"
            @click="verifyOpen = false"
          >
            {{ t("home.verifyLaterAction") }}
          </button>
        </div>
      </section>
    </div>
  </section>
</template>
