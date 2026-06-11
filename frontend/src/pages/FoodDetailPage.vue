<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import EvidenceThumb from "@/components/EvidenceThumb.vue";
import { useGeolocation } from "@/features/local-food/useGeolocation";
import {
  createSubscription,
  getFoodDetail,
  saveItem
} from "@/features/local-food/api";
import type {
  FoodDetailResponse,
  ShopCandidateItem
} from "@/entities/local-food/types";

const route = useRoute();
const router = useRouter();
const food = ref<FoodDetailResponse | null>(null);
const loading = ref(true);
const error = ref("");
const actionLoading = ref<"save" | "subscribe" | null>(null);
const actionMessage = ref("");
const actionError = ref("");
const sortByDistance = ref(false);

const {
  distanceTo,
  distanceLabel,
  locating,
  denied,
  requestLocation,
  userPosition
} = useGeolocation();

// Map shop_id -> first evidence photo, so each compared shop can show a real shot.
const shopPhotos = computed<Record<number, string>>(() => {
  const map: Record<number, string> = {};
  if (!food.value) {
    return map;
  }
  for (const ev of food.value.recent_evidence) {
    if (ev.photos && ev.photos.length && map[ev.shop_id] === undefined) {
      map[ev.shop_id] = ev.photos[0];
    }
  }
  return map;
});

function candidatePhoto(candidate: ShopCandidateItem): string {
  return shopPhotos.value[candidate.shop.id] ?? "";
}

function candidateDistance(candidate: ShopCandidateItem): string | null {
  return distanceLabel({
    lat: candidate.shop.geo_lat,
    lng: candidate.shop.geo_lng
  });
}

const orderedCandidates = computed<ShopCandidateItem[]>(() => {
  const list = food.value ? [...food.value.shop_candidates] : [];
  if (!sortByDistance.value || !userPosition.value) {
    return list;
  }
  return list.sort((a, b) => {
    const da = distanceTo({ lat: a.shop.geo_lat, lng: a.shop.geo_lng });
    const db = distanceTo({ lat: b.shop.geo_lat, lng: b.shop.geo_lng });
    if (da === null) {
      return 1;
    }
    if (db === null) {
      return -1;
    }
    return da - db;
  });
});

function toggleDistanceSort() {
  if (!userPosition.value) {
    requestLocation();
    sortByDistance.value = true;
    return;
  }
  sortByDistance.value = !sortByDistance.value;
}

function heroPhoto(): string {
  if (!food.value) {
    return "";
  }
  for (const ev of food.value.recent_evidence) {
    if (ev.photos && ev.photos.length) {
      return ev.photos[0];
    }
  }
  return "";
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

function seasonText(item: FoodDetailResponse) {
  if (item.season_start_month && item.season_end_month) {
    return `${item.season_start_month}-${item.season_end_month}月`;
  }
  if (item.best_months.length) {
    return `推荐 ${item.best_months.join("、")}月`;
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

function signatureLabel(value: string) {
  const labels: Record<string, string> = {
    must_try: "代表性强",
    recommended: "稳定推荐",
    optional: "可顺路吃",
    disputed: "有争议"
  };
  return labels[value] ?? "待判断";
}

function touristRiskLabel(value: string) {
  const labels: Record<string, string> = {
    low: "游客化低",
    medium: "游客化中",
    high: "游客化高",
    unknown: "游客化待确认"
  };
  return labels[value] ?? "游客化待确认";
}

function dishEvaluation(candidate: ShopCandidateItem) {
  if (candidate.dish_evaluation_summary) {
    return candidate.dish_evaluation_summary;
  }
  if (candidate.signature_level === "must_try") {
    return "这家店和这道菜的绑定度高，适合作为第一选择。";
  }
  if (candidate.signature_level === "disputed") {
    return "这家店有争议，建议先看最近真实评价再决定。";
  }
  if (candidate.evidence_count >= 3) {
    return "已有多条到店评价，适合用来判断当前稳定性。";
  }
  return "真实评价仍偏少，适合作为待验证候选。";
}

function shopRankLabel(index: number) {
  if (index === 0) {
    return "首选";
  }
  return `候选 ${index + 1}`;
}

async function loadFood() {
  const foodId = String(route.params.foodId ?? "");
  if (!foodId) {
    error.value = "食物条目不存在。";
    loading.value = false;
    return;
  }
  loading.value = true;
  error.value = "";
  try {
    food.value = await getFoodDetail(foodId);
  } catch {
    error.value = "食物详情暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

async function saveFood() {
  if (!food.value) {
    return;
  }
  actionLoading.value = "save";
  actionMessage.value = "";
  actionError.value = "";
  try {
    await saveItem({
      target_type: "food_item",
      target_id: food.value.id
    });
    actionMessage.value = "已收藏这道本地食物。";
  } catch {
    actionError.value = "收藏失败，请稍后再试。";
  } finally {
    actionLoading.value = null;
  }
}

async function subscribeFood() {
  if (!food.value) {
    return;
  }
  actionLoading.value = "subscribe";
  actionMessage.value = "";
  actionError.value = "";
  try {
    await createSubscription({
      subscription_type: "food_supply_status",
      target_type: "food_item",
      target_id: food.value.id
    });
    actionMessage.value = "已订阅上市和售罄提醒。";
  } catch {
    actionError.value = "订阅失败，请稍后再试。";
  } finally {
    actionLoading.value = null;
  }
}

onMounted(() => {
  void loadFood();
});

watch(
  () => route.params.foodId,
  () => {
    void loadFood();
  }
);
</script>

<template>
  <section class="lf-page">
    <header class="lf-detail-topbar">
      <button class="lf-icon-button" type="button" @click="router.back()">
        <AppIcon name="arrow-left" :size="20" />
      </button>
      <RouterLink class="lf-text-link" to="/">返回在地</RouterLink>
    </header>

    <div v-if="loading" class="lf-stack">
      <div class="lf-skeleton lf-skeleton--hero"></div>
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <div v-else-if="error || !food" class="lf-empty">
      <strong>{{ error || "食物条目不存在。" }}</strong>
      <button class="lf-primary-button" type="button" @click="loadFood">
        重新加载
      </button>
    </div>

    <template v-else>
      <section class="lf-detail-hero lf-detail-hero--media">
        <EvidenceThumb
          class="lf-detail-hero__thumb"
          :src="heroPhoto()"
          :label="food.name"
          :category="food.category"
          verified
        />
        <div class="lf-detail-hero__body">
          <span
            class="lf-status-pill"
            :data-status="food.supply_summary.primary_status"
          >
            {{ supplyLabel(food.supply_summary.primary_status) }}
          </span>
          <h1>{{ food.name }}</h1>
          <p>{{ food.description }}</p>
          <div class="lf-meta-row">
            <span>{{ food.region.name }}</span>
            <span>{{ categoryLabel(food.category) }}</span>
            <span>{{ seasonText(food) }}</span>
          </div>
        </div>
        <div class="lf-action-row">
          <button
            class="lf-primary-button"
            type="button"
            :disabled="actionLoading !== null"
            @click="saveFood"
          >
            {{ actionLoading === "save" ? "收藏中" : "收藏食物" }}
          </button>
          <button
            class="lf-secondary-button"
            type="button"
            :disabled="actionLoading !== null"
            @click="subscribeFood"
          >
            {{ actionLoading === "subscribe" ? "订阅中" : "订阅状态" }}
          </button>
        </div>
        <p v-if="actionMessage" class="lf-form-message">
          {{ actionMessage }}
        </p>
        <p v-if="actionError" class="lf-form-message lf-form-message--error">
          {{ actionError }}
        </p>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>为什么本地</h2>
        </div>
        <p class="lf-body-copy">{{ food.local_reason }}</p>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>同一道菜去哪家吃</h2>
          <button
            type="button"
            class="lf-sort-toggle"
            :class="{ 'is-active': sortByDistance && userPosition }"
            :disabled="locating"
            @click="toggleDistanceSort"
          >
            <AppIcon name="locate" :size="14" />
            {{
              locating
                ? "定位中…"
                : sortByDistance && userPosition
                  ? "按距离排序中"
                  : "按距离排序"
            }}
          </button>
        </div>
        <p v-if="denied" class="lf-muted-line">
          定位被拒，已按推荐顺序排列。开启系统定位后可按距离比较。
        </p>
        <div class="lf-shop-list">
          <RouterLink
            v-for="(candidate, index) in orderedCandidates"
            :key="candidate.food_shop_id"
            class="lf-shop-row lf-shop-row--compare"
            :to="`/shops/${candidate.shop.id}`"
          >
            <EvidenceThumb
              :src="candidatePhoto(candidate)"
              :label="candidate.shop.name"
              size="sm"
              :verified="Boolean(candidatePhoto(candidate))"
            />
            <div class="lf-shop-row__body">
              <div class="lf-discovery-row__head">
                <span class="lf-type-pill">{{ shopRankLabel(index) }}</span>
                <span>{{ signatureLabel(candidate.signature_level) }}</span>
              </div>
              <div class="lf-food-row__title">
                <h3>{{ candidate.shop.name }}</h3>
                <span
                  class="lf-status-pill"
                  :data-status="candidate.current_supply_status"
                >
                  {{ supplyLabel(candidate.current_supply_status) }}
                </span>
              </div>
              <p>{{ dishEvaluation(candidate) }}</p>
              <p v-if="candidate.authenticity_note" class="lf-muted-line">
                {{ candidate.authenticity_note }}
              </p>
              <div class="lf-meta-row">
                <span
                  v-if="candidateDistance(candidate)"
                  class="lf-meta-distance"
                >
                  <AppIcon name="locate" :size="13" />
                  {{ candidateDistance(candidate) }}
                </span>
                <span>{{ candidate.shop.price_range }}</span>
                <span
                  >稳定度 {{ Math.round(candidate.shop.stability_score) }}</span
                >
                <span>评价 {{ candidate.evidence_count }} 条</span>
                <span v-if="candidate.repeat_visit_count">
                  复访 {{ candidate.repeat_visit_count }} 次
                </span>
                <span>最近 {{ relativeTime(candidate.latest_status_at) }}</span>
                <span>{{
                  touristRiskLabel(candidate.shop.tourist_risk_level)
                }}</span>
              </div>
              <div v-if="candidate.risk_tags.length" class="lf-meta-row">
                <span v-for="tag in candidate.risk_tags" :key="tag">
                  {{ tag }}
                </span>
              </div>
              <p v-if="candidate.dispute_summary" class="lf-muted-line">
                争议：{{ candidate.dispute_summary }}
              </p>
            </div>
            <AppIcon name="chevron-right" :size="18" />
          </RouterLink>
        </div>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>最近真实评价</h2>
        </div>
        <div class="lf-evidence-list">
          <RouterLink
            v-for="item in food.recent_evidence"
            :key="item.id"
            class="lf-evidence-row"
            :to="`/shops/${item.shop_id}`"
          >
            <strong>{{ item.hunter.name }} · {{ item.shop_name }}</strong>
            <p>{{ item.reason }}</p>
            <div v-if="item.photos.length" class="lf-photo-strip">
              <img
                v-for="(photo, i) in item.photos"
                :key="i"
                :src="photo"
                :alt="`${item.food_name} 实拍`"
                loading="lazy"
                decoding="async"
              />
            </div>
            <div class="lf-meta-row">
              <span>{{ item.price_paid }}</span>
              <span>{{ supplyLabel(item.status_observed) }}</span>
              <span>{{ relativeTime(item.posted_at) }}</span>
            </div>
          </RouterLink>
        </div>
      </section>

      <section v-if="food.common_misunderstandings.length" class="lf-section">
        <div class="lf-section__head">
          <h2>避坑提示</h2>
        </div>
        <ul class="lf-note-list">
          <li v-for="item in food.common_misunderstandings" :key="item">
            {{ item }}
          </li>
        </ul>
      </section>
    </template>
  </section>
</template>
