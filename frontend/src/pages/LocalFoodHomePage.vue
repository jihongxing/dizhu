<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import EvidenceThumb from "@/components/EvidenceThumb.vue";
import { useGeolocation } from "@/features/local-food/useGeolocation";
import {
  getFoodDetail,
  getRegion,
  listDiscoveryLeads,
  listRegionFoods,
  listRegions
} from "@/features/local-food/api";
import type {
  DiscoveryLeadItem,
  FoodDetailResponse,
  FoodItem,
  RegionItem
} from "@/entities/local-food/types";

const STORAGE_KEY = "lf_current_region_id";
const stored = localStorage.getItem(STORAGE_KEY);
const currentRegionId = ref<number>(stored ? Number(stored) : 310500);

const region = ref<RegionItem | null>(null);
const regions = ref<RegionItem[]>([]);
const foods = ref<FoodDetailResponse[]>([]);
const discoveryLeads = ref<DiscoveryLeadItem[]>([]);
const loading = ref(true);
const error = ref("");
const activeStatus = ref("all");
const showCityPicker = ref(false);

const statusFilters = [
  { value: "all", label: "全部" },
  { value: "available", label: "今日可吃" },
  { value: "coming_soon", label: "即将上市" },
  { value: "sold_out_today", label: "今日售罄" },
  { value: "season_ended", label: "已过季" }
];

const visibleFoods = computed(() => {
  if (activeStatus.value === "all") {
    return foods.value;
  }
  return foods.value.filter(
    (food) => food.supply_summary.primary_status === activeStatus.value
  );
});

const heroFood = computed(() => foods.value[0]);

const currentCityName = computed(() => region.value?.name ?? "苏州");

const citySummary = computed(
  () =>
    region.value?.food_culture_summary ||
    region.value?.description ||
    "先选地方，再看这里现在值得吃什么。"
);

const availableCount = computed(
  () =>
    foods.value.filter(
      (food) => food.supply_summary.primary_status === "available"
    ).length
);

const discoveryCount = computed(() => discoveryLeads.value.length);

const {
  distanceTo,
  distanceLabel,
  locating,
  denied,
  requestLocation,
  userPosition,
  rankRegionsByDistance
} = useGeolocation();

const rankedRegions = computed(() => rankRegionsByDistance(regions.value));

const nearestRegionId = computed(() => rankedRegions.value.nearest?.id ?? null);

function openCityPicker() {
  showCityPicker.value = !showCityPicker.value;
  if (showCityPicker.value && !userPosition.value && !locating.value) {
    requestLocation();
  }
}

function regionDistanceLabel(region: RegionItem): string | null {
  return distanceLabel({ lat: region.center_lat, lng: region.center_lng });
}

function foodPhoto(food: FoodDetailResponse): string {
  for (const ev of food.recent_evidence) {
    if (ev.photos && ev.photos.length) {
      return ev.photos[0];
    }
  }
  return "";
}

function nearestShopDistance(food: FoodDetailResponse): string | null {
  if (!userPosition.value) {
    return null;
  }
  let nearest: { lat: number; lng: number } | null = null;
  let best: number | null = null;
  for (const candidate of food.shop_candidates) {
    const point = {
      lat: candidate.shop.geo_lat,
      lng: candidate.shop.geo_lng
    };
    const meters = distanceTo(point);
    if (meters !== null && (best === null || meters < best)) {
      best = meters;
      nearest = point;
    }
  }
  return nearest ? distanceLabel(nearest) : null;
}

function supplyLabel(status: string) {
  const labels: Record<string, string> = {
    available: "今日可吃",
    coming_soon: "即将上市",
    sold_out_today: "今日售罄",
    season_ended: "已过季",
    temporarily_unavailable: "暂不可吃",
    unknown: "待验证"
  };
  return labels[status] ?? "待验证";
}

function categoryLabel(category: string) {
  const labels: Record<string, string> = {
    seasonal: "时令特色",
    local_signature: "地方代表菜",
    long_term_classic: "长期口碑",
    festival: "节庆食物",
    ingredient: "地方食材"
  };
  return labels[category] ?? category;
}

function seasonText(food: FoodItem) {
  if (food.season_start_month && food.season_end_month) {
    return `${food.season_start_month}-${food.season_end_month}月`;
  }
  if (food.best_months.length) {
    return `推荐 ${food.best_months.join("、")}月`;
  }
  return "长期供应";
}

function relativeTime(value?: string) {
  if (!value) {
    return "待确认";
  }
  const date = new Date(value);
  const diff = Date.now() - date.getTime();
  const hours = Math.max(1, Math.round(diff / 1000 / 60 / 60));
  if (hours < 24) {
    return `${hours} 小时前`;
  }
  return `${Math.round(hours / 24)} 天前`;
}

function leadTypeLabel(value: string) {
  const labels: Record<string, string> = {
    new_dish: "新菜线索",
    new_shop: "新店线索",
    status_change: "状态变化",
    repeat_visit: "复访确认",
    dispute_update: "争议更新",
    official_update_pending_verification: "官方待验证"
  };
  return labels[value] ?? "发现线索";
}

function switchCity(regionId: number) {
  showCityPicker.value = false;
  if (regionId === currentRegionId.value) {
    return;
  }
  currentRegionId.value = regionId;
  localStorage.setItem(STORAGE_KEY, String(regionId));
  void loadHome();
}

async function loadHome() {
  loading.value = true;
  error.value = "";
  try {
    const [regionResponse, regionsResponse, foodResponse, discoveryResponse] =
      await Promise.all([
        getRegion(currentRegionId.value),
        listRegions(),
        listRegionFoods(currentRegionId.value),
        listDiscoveryLeads({ regionId: currentRegionId.value, limit: 3 })
      ]);
    region.value = regionResponse;
    regions.value = regionsResponse.items;
    discoveryLeads.value = discoveryResponse.items;
    const details = await Promise.all(
      foodResponse.items.map((food) => getFoodDetail(food.id))
    );
    foods.value = details;
  } catch {
    error.value = "在地清单暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadHome();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-topbar">
      <div>
        <p class="lf-kicker">在地</p>
        <button class="lf-city-trigger" type="button" @click="openCityPicker">
          <h1>{{ currentCityName }}现在值得吃什么</h1>
          <AppIcon name="chevron-down" :size="16" />
        </button>
        <p class="lf-topbar__summary">{{ citySummary }}</p>
      </div>
      <RouterLink
        class="lf-icon-button"
        to="/search"
        aria-label="选择位置或搜索"
      >
        <AppIcon name="search" :size="20" />
      </RouterLink>
    </header>

    <button
      v-if="!userPosition"
      class="lf-locate-banner"
      type="button"
      :disabled="locating"
      @click="requestLocation"
    >
      <AppIcon name="locate" :size="16" />
      <span>{{
        locating
          ? "正在定位…"
          : denied
            ? "定位被拒，点此重试以显示距离"
            : "开启定位，按距离看哪家最近"
      }}</span>
    </button>

    <div v-if="showCityPicker" class="lf-city-picker">
      <p v-if="locating" class="lf-muted-line">
        正在定位，稍后为你推荐最近城市…
      </p>
      <p v-else-if="denied" class="lf-muted-line">
        定位被拒，开启系统定位后可推荐离你最近的城市。
      </p>
      <p
        v-else-if="userPosition && !rankedRegions.withinCoverage"
        class="lf-muted-line"
      >
        你附近暂无覆盖城市，先手选一个看看。
      </p>
      <button
        v-for="item in rankedRegions.ranked"
        :key="item.id"
        class="lf-city-option"
        :class="{ 'is-active': item.id === currentRegionId }"
        type="button"
        @click="switchCity(item.id)"
      >
        <div class="lf-city-option__head">
          <strong>{{ item.name }}</strong>
          <span
            v-if="item.id === nearestRegionId && rankedRegions.withinCoverage"
            class="lf-nearest-badge"
          >
            <AppIcon name="locate" :size="12" />
            离你最近 {{ regionDistanceLabel(item) }}
          </span>
          <span
            v-else-if="userPosition && regionDistanceLabel(item)"
            class="lf-city-option__distance"
          >
            {{ regionDistanceLabel(item) }}
          </span>
        </div>
        <span>{{ item.description }}</span>
      </button>
    </div>

    <div v-if="loading" class="lf-stack">
      <div class="lf-skeleton lf-skeleton--hero"></div>
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <div v-else-if="error" class="lf-empty">
      <strong>{{ error }}</strong>
      <button class="lf-primary-button" type="button" @click="loadHome">
        重新加载
      </button>
    </div>

    <template v-else>
      <section v-if="heroFood" class="lf-hero-panel">
        <EvidenceThumb
          class="lf-hero-panel__thumb"
          :src="foodPhoto(heroFood)"
          :label="heroFood.name"
          :category="heroFood.category"
          size="md"
          verified
        />
        <div class="lf-hero-panel__text">
          <p class="lf-kicker">本地当季菜单</p>
          <span
            class="lf-status-pill"
            :data-status="heroFood.supply_summary.primary_status"
          >
            {{ supplyLabel(heroFood.supply_summary.primary_status) }}
          </span>
          <h2>{{ heroFood.name }}</h2>
          <p>{{ heroFood.local_reason }}</p>
          <div class="lf-meta-row">
            <span v-if="nearestShopDistance(heroFood)" class="lf-meta-distance">
              <AppIcon name="locate" :size="13" />
              最近 {{ nearestShopDistance(heroFood) }}
            </span>
            <span>{{ categoryLabel(heroFood.category) }}</span>
            <span>{{ seasonText(heroFood) }}</span>
            <span>{{ heroFood.shop_candidates.length }} 家店</span>
            <span
              >最近
              {{ relativeTime(heroFood.supply_summary.latest_status_at) }}</span
            >
          </div>
          <RouterLink class="lf-primary-button" :to="`/foods/${heroFood.id}`">
            查看去哪吃
          </RouterLink>
        </div>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>按状态看这个地方</h2>
          <span
            >{{ visibleFoods.length }} 个条目 ·
            {{ availableCount }} 个今日可吃</span
          >
        </div>
        <div class="lf-segmented" aria-label="供应状态">
          <button
            v-for="item in statusFilters"
            :key="item.value"
            type="button"
            :class="{ 'is-active': activeStatus === item.value }"
            @click="activeStatus = item.value"
          >
            {{ item.label }}
          </button>
        </div>
      </section>

      <section class="lf-food-list" aria-label="地方特色食物">
        <RouterLink
          v-for="food in visibleFoods"
          :key="food.id"
          class="lf-food-row"
          :to="`/foods/${food.id}`"
        >
          <EvidenceThumb
            :src="foodPhoto(food)"
            :label="food.name"
            :category="food.category"
            verified
          />
          <div class="lf-food-row__main">
            <div class="lf-food-row__title">
              <h3>{{ food.name }}</h3>
              <span
                class="lf-status-pill"
                :data-status="food.supply_summary.primary_status"
              >
                {{ supplyLabel(food.supply_summary.primary_status) }}
              </span>
            </div>
            <p>{{ food.description }}</p>
            <div class="lf-meta-row">
              <span v-if="nearestShopDistance(food)" class="lf-meta-distance">
                <AppIcon name="locate" :size="13" />
                最近 {{ nearestShopDistance(food) }}
              </span>
              <span>{{ categoryLabel(food.category) }}</span>
              <span>{{ seasonText(food) }}</span>
              <span
                >最近确认
                {{ relativeTime(food.supply_summary.latest_status_at) }}</span
              >
              <span>{{ food.shop_candidates.length }} 家店可比较</span>
            </div>
          </div>
          <AppIcon name="chevron-right" :size="18" />
        </RouterLink>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>猎人刚发现</h2>
          <RouterLink to="/discover">查看全部</RouterLink>
        </div>
        <p class="lf-body-copy">
          {{ discoveryCount }}
          条新线索来自真实到店记录，用来判断新菜、新店和供应状态。
        </p>
        <div class="lf-evidence-list">
          <RouterLink
            v-for="item in discoveryLeads"
            :key="item.id"
            class="lf-evidence-row"
            :to="
              item.food
                ? `/foods/${item.food.id}`
                : item.shop
                  ? `/shops/${item.shop.id}`
                  : '/discover'
            "
          >
            <div class="lf-discovery-row__head">
              <span
                class="lf-status-pill"
                :data-status="item.status || item.verification_status"
              >
                {{ leadTypeLabel(item.lead_type) }}
              </span>
              <span>{{ relativeTime(item.created_at) }}</span>
            </div>
            <strong>{{ item.title }}</strong>
            <p>{{ item.body }}</p>
            <div class="lf-meta-row">
              <span>{{ item.source_label }}</span>
              <span>{{ item.region.name }}</span>
              <span v-if="item.food">{{ item.food.name }}</span>
              <span v-if="item.status">{{ supplyLabel(item.status) }}</span>
            </div>
          </RouterLink>
        </div>
      </section>
    </template>
  </section>
</template>
