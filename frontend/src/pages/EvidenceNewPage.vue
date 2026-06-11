<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import { useGeolocation } from "@/features/local-food/useGeolocation";
import {
  createEvidence,
  listFoodShops,
  listRegionFoods,
  listRegions
} from "@/features/local-food/api";
import type {
  CreateEvidenceRequest,
  FoodItem,
  RegionItem,
  ShopCandidateItem
} from "@/entities/local-food/types";

const defaultHunterId = 8001;

const router = useRouter();
const regions = ref<RegionItem[]>([]);
const regionId = ref<number>(310500);
const foods = ref<FoodItem[]>([]);
const shopCandidates = ref<ShopCandidateItem[]>([]);
const foodId = ref<number | null>(null);
const shopId = ref<number | null>(null);
const orderedItems = ref("");
const pricePaid = ref("");
const visitedAt = ref(toLocalDateTimeValue(new Date()));
const recommendation =
  ref<CreateEvidenceRequest["recommendation"]>("recommend");
const statusObserved =
  ref<CreateEvidenceRequest["status_observed"]>("available");
const reason = ref("");
const localityComment = ref("");
const touristComment = ref("");
const isRepeatVisit = ref(true);
const loading = ref(true);
const regionsLoading = ref(true);
const shopsLoading = ref(false);
const submitting = ref(false);
const error = ref("");
const success = ref("");
const showCityPicker = ref(false);

const selectedFood = computed(() =>
  foods.value.find((item) => item.id === foodId.value)
);

const selectedShop = computed(() =>
  shopCandidates.value.find((item) => item.shop.id === shopId.value)
);

const canSubmit = computed(
  () =>
    Boolean(foodId.value) &&
    Boolean(shopId.value) &&
    orderedItems.value.trim().length > 0 &&
    reason.value.trim().length >= 8 &&
    visitedAt.value.trim().length > 0 &&
    !submitting.value
);

const selectedRegionName = computed(
  () => regions.value.find((r) => r.id === regionId.value)?.name ?? "苏州"
);

const {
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

const statusOptions: Array<{
  value: CreateEvidenceRequest["status_observed"];
  label: string;
}> = [
  { value: "available", label: "今日可吃" },
  { value: "sold_out_today", label: "今日售罄" },
  { value: "coming_soon", label: "即将上市" },
  { value: "season_ended", label: "已过季" },
  { value: "temporarily_unavailable", label: "暂不可吃" },
  { value: "unknown", label: "待验证" }
];

const recommendationOptions: Array<{
  value: CreateEvidenceRequest["recommendation"];
  label: string;
}> = [
  { value: "recommend", label: "推荐" },
  { value: "neutral", label: "中立" },
  { value: "not_recommend", label: "不推荐" }
];

function toLocalDateTimeValue(value: Date) {
  const offset = value.getTimezoneOffset() * 60_000;
  return new Date(value.getTime() - offset).toISOString().slice(0, 16);
}

function toRfc3339(value: string) {
  return new Date(value).toISOString();
}

async function loadRegions() {
  regionsLoading.value = true;
  try {
    const response = await listRegions();
    regions.value = response.items;
    if (
      response.items.length > 0 &&
      !response.items.find((r) => r.id === regionId.value)
    ) {
      regionId.value = response.items[0].id;
    }
  } catch {
    error.value = "城市列表加载失败。";
  } finally {
    regionsLoading.value = false;
  }
}

async function loadFoods() {
  loading.value = true;
  error.value = "";
  try {
    const response = await listRegionFoods(regionId.value);
    foods.value = response.items;
    foodId.value = response.items[0]?.id ?? null;
  } catch {
    error.value = "投稿入口暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

async function loadShops(nextFoodId: number | null) {
  shopCandidates.value = [];
  shopId.value = null;
  if (!nextFoodId) {
    return;
  }
  shopsLoading.value = true;
  try {
    const response = await listFoodShops(nextFoodId);
    shopCandidates.value = response.items;
    shopId.value = response.items[0]?.shop.id ?? null;
  } catch {
    error.value = "关联店铺暂时加载失败。";
  } finally {
    shopsLoading.value = false;
  }
}

function switchCity(nextRegionId: number) {
  showCityPicker.value = false;
  if (nextRegionId === regionId.value) {
    return;
  }
  regionId.value = nextRegionId;
  void loadFoods();
}

async function submitEvidence() {
  if (!canSubmit.value || !foodId.value || !shopId.value) {
    return;
  }
  submitting.value = true;
  error.value = "";
  success.value = "";
  try {
    const response = await createEvidence({
      hunter_id: defaultHunterId,
      food_item_id: foodId.value,
      shop_id: shopId.value,
      visited_at: toRfc3339(visitedAt.value),
      photos: [],
      ordered_items: orderedItems.value
        .split(/[,\n，、]/)
        .map((item) => item.trim())
        .filter(Boolean),
      price_paid: pricePaid.value.trim(),
      recommendation: recommendation.value,
      reason: reason.value.trim(),
      locality_comment: localityComment.value.trim(),
      tourist_comment: touristComment.value.trim(),
      status_observed: statusObserved.value,
      is_repeat_visit: isRepeatVisit.value
    });
    success.value = "真实评价已提交，并同步进入发现流。";
    await router.push(`/shops/${response.shop_id}`);
  } catch {
    error.value = "真实评价提交失败，请检查字段后重试。";
  } finally {
    submitting.value = false;
  }
}

watch(foodId, (value) => {
  void loadShops(value);
});

onMounted(() => {
  void loadRegions();
  void loadFoods();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-detail-topbar">
      <RouterLink class="lf-icon-button" to="/discover" aria-label="返回发现">
        <AppIcon name="arrow-left" :size="20" />
      </RouterLink>
      <RouterLink class="lf-text-link" to="/discover">返回发现</RouterLink>
    </header>

    <section class="lf-detail-hero">
      <span class="lf-status-pill" data-status="available">真实到店</span>
      <h1>发布真实评价</h1>
      <p>
        评价会绑定城市、食物、店铺和到店时间，并同步更新这家店当前供应状态。
      </p>
    </section>

    <div v-if="regionsLoading || loading" class="lf-stack">
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <form v-else class="lf-form" @submit.prevent="submitEvidence">
      <div v-if="error" class="lf-form-message lf-form-message--error">
        {{ error }}
      </div>
      <div v-if="success" class="lf-form-message">{{ success }}</div>

      <label class="lf-field">
        <span>城市</span>
        <button class="lf-field-trigger" type="button" @click="openCityPicker">
          <span>{{ selectedRegionName }}</span>
          <AppIcon name="chevron-down" :size="14" />
        </button>
      </label>

      <div v-if="showCityPicker" class="lf-city-picker lf-city-picker--inline">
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
          :class="{ 'is-active': item.id === regionId }"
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

      <label class="lf-field">
        <span>食物</span>
        <select v-model.number="foodId">
          <option v-for="item in foods" :key="item.id" :value="item.id">
            {{ item.name }}
          </option>
        </select>
      </label>

      <label class="lf-field">
        <span>店铺</span>
        <select v-model.number="shopId" :disabled="shopsLoading">
          <option
            v-for="candidate in shopCandidates"
            :key="candidate.food_shop_id"
            :value="candidate.shop.id"
          >
            {{ candidate.shop.name }} · {{ candidate.shop.address }}
          </option>
        </select>
      </label>

      <div v-if="selectedFood && selectedShop" class="lf-official-block">
        <span>当前绑定</span>
        <strong>{{ selectedFood.name }} · {{ selectedShop.shop.name }}</strong>
        <p>状态会写入这组食物与店铺关系，不影响其他店铺。</p>
      </div>

      <label class="lf-field">
        <span>到店时间</span>
        <input v-model="visitedAt" type="datetime-local" />
      </label>

      <label class="lf-field">
        <span>点了什么</span>
        <input
          v-model="orderedItems"
          type="text"
          placeholder="例如：三虾面、焖肉面"
        />
      </label>

      <label class="lf-field">
        <span>实付价格</span>
        <input v-model="pricePaid" type="text" placeholder="例如：¥128" />
      </label>

      <div class="lf-form-grid">
        <label class="lf-field">
          <span>观察到的供应状态</span>
          <select v-model="statusObserved">
            <option
              v-for="item in statusOptions"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </option>
          </select>
        </label>

        <label class="lf-field">
          <span>推荐判断</span>
          <select v-model="recommendation">
            <option
              v-for="item in recommendationOptions"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </option>
          </select>
        </label>
      </div>

      <label class="lf-field">
        <span>真实评价</span>
        <textarea
          v-model="reason"
          rows="4"
          placeholder="写清楚时间、供应情况、出品状态和你为什么这样判断。"
        ></textarea>
      </label>

      <label class="lf-field">
        <span>本地性补充</span>
        <textarea
          v-model="localityComment"
          rows="3"
          placeholder="比如是不是本地复访型店、是否符合这道食物的传统判断。"
        ></textarea>
      </label>

      <label class="lf-field">
        <span>给外地用户的提醒</span>
        <textarea
          v-model="touristComment"
          rows="3"
          placeholder="比如售罄风险、排队时段、是否值得专程去。"
        ></textarea>
      </label>

      <label class="lf-check-row">
        <input v-model="isRepeatVisit" type="checkbox" />
        <span>这是我复访或熟悉的店</span>
      </label>

      <button class="lf-primary-button" type="submit" :disabled="!canSubmit">
        {{ submitting ? "提交中..." : "提交真实评价" }}
      </button>
    </form>
  </section>
</template>
