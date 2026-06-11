<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import EvidenceThumb from "@/components/EvidenceThumb.vue";
import { useGeolocation } from "@/features/local-food/useGeolocation";
import {
  createShopCertification,
  createSubscription,
  getShopCertification,
  getShopDetail,
  listShopUpdates,
  saveItem
} from "@/features/local-food/api";
import type {
  ShopCertificationItem,
  ShopDetailResponse,
  ShopUpdateItem
} from "@/entities/local-food/types";

const route = useRoute();
const router = useRouter();
const shop = ref<ShopDetailResponse | null>(null);
const certification = ref<ShopCertificationItem | null>(null);
const shopUpdates = ref<ShopUpdateItem[]>([]);
const loading = ref(true);
const error = ref("");
const certLoading = ref(false);
const updatesLoading = ref(false);
const actionLoading = ref<"save" | "subscribe" | "certify" | null>(null);
const actionMessage = ref("");
const actionError = ref("");

const { distanceLabel, locating, requestLocation } = useGeolocation();

const shopDistance = computed<string | null>(() => {
  if (!shop.value) {
    return null;
  }
  return distanceLabel({ lat: shop.value.geo_lat, lng: shop.value.geo_lng });
});

const heroPhoto = computed<string>(() => {
  if (!shop.value) {
    return "";
  }
  for (const ev of shop.value.recent_evidence) {
    if (ev.photos && ev.photos.length) {
      return ev.photos[0];
    }
  }
  return "";
});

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

function certificationLabel(status: string) {
  return status === "certified" ? "已认证 · 官方店铺" : "未认证店铺";
}

function signatureLabel(value: string) {
  const labels: Record<string, string> = {
    must_try: "代表吃法",
    recommended: "值得一试",
    optional: "可顺路"
  };
  return labels[value] ?? value;
}

function shopTypeLabel(value: string) {
  const labels: Record<string, string> = {
    noodle_shop: "面馆",
    street_stall: "街边摊",
    pastry_shop: "糕点店",
    local_restaurant: "本地餐馆",
    snack_shop: "小吃店"
  };
  return labels[value] ?? "本地小店";
}

function touristRiskLabel(value: string) {
  const labels: Record<string, string> = {
    low: "较低，本地人为主",
    medium: "中等，本地外地都有",
    high: "较高，游客偏多"
  };
  return labels[value] ?? "待确认";
}

function relativeTime(value?: string) {
  if (!value) {
    return "待确认";
  }
  const date = new Date(value);
  const diff = Date.now() - date.getTime();
  const hours = Math.max(1, Math.round(diff / 1000 / 60 / 60));
  return hours < 24 ? `${hours} 小时前` : `${Math.round(hours / 24)} 天前`;
}

function expiryLabel(value?: string) {
  if (!value) {
    return "待确认";
  }
  const date = new Date(value);
  const days = Math.round((date.getTime() - Date.now()) / 1000 / 60 / 60 / 24);
  const dateText = `${date.getFullYear()}年${date.getMonth() + 1}月${date.getDate()}日`;
  if (days < 0) {
    return `已到期 · ${dateText}`;
  }
  if (days === 0) {
    return `今日到期 · ${dateText}`;
  }
  return `还有 ${days} 天 · ${dateText}`;
}

async function loadShop() {
  const shopId = String(route.params.shopId ?? "");
  if (!shopId) {
    error.value = "店铺不存在。";
    loading.value = false;
    return;
  }
  loading.value = true;
  error.value = "";
  try {
    shop.value = await getShopDetail(shopId);
    void loadCertification(shopId);
    void loadUpdates(shopId);
  } catch {
    error.value = "店铺详情暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

async function loadCertification(shopId: string) {
  certLoading.value = true;
  try {
    certification.value = await getShopCertification(shopId);
  } catch {
    certification.value = null;
  } finally {
    certLoading.value = false;
  }
}

async function loadUpdates(shopId: string) {
  if (!shop.value?.can_publish_official_updates) {
    return;
  }
  updatesLoading.value = true;
  try {
    const response = await listShopUpdates(shopId);
    shopUpdates.value = response.items;
  } catch {
    shopUpdates.value = [];
  } finally {
    updatesLoading.value = false;
  }
}

async function saveShop() {
  if (!shop.value) {
    return;
  }
  actionLoading.value = "save";
  actionMessage.value = "";
  actionError.value = "";
  try {
    await saveItem({
      target_type: "shop",
      target_id: shop.value.id
    });
    actionMessage.value = "已收藏这家店。";
  } catch {
    actionError.value = "收藏失败，请稍后再试。";
  } finally {
    actionLoading.value = null;
  }
}

async function subscribeShop() {
  if (!shop.value) {
    return;
  }
  actionLoading.value = "subscribe";
  actionMessage.value = "";
  actionError.value = "";
  try {
    await createSubscription({
      subscription_type: "shop_updates",
      target_type: "shop",
      target_id: shop.value.id
    });
    actionMessage.value = "已订阅这家店的上新提醒。";
  } catch {
    actionError.value = "订阅失败，请稍后再试。";
  } finally {
    actionLoading.value = null;
  }
}

async function certifyShop() {
  if (!shop.value) {
    return;
  }
  actionLoading.value = "certify";
  actionMessage.value = "";
  actionError.value = "";
  try {
    const result = await createShopCertification(shop.value.id, {});
    certification.value = result;
    shop.value.certification_status = result.status;
    shop.value.certified_until = result.expires_at;
    actionMessage.value =
      "认证成功！店铺已获得官方身份标识，并可发布官方上新。";
  } catch {
    actionError.value = "认证失败，请稍后再试。";
  } finally {
    actionLoading.value = null;
  }
}

onMounted(() => {
  void loadShop();
});

watch(
  () => route.params.shopId,
  () => {
    void loadShop();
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
    </div>

    <div v-else-if="error || !shop" class="lf-empty">
      <strong>{{ error || "店铺不存在。" }}</strong>
      <button class="lf-primary-button" type="button" @click="loadShop">
        重新加载
      </button>
    </div>

    <template v-else>
      <section class="lf-detail-hero lf-detail-hero--media">
        <EvidenceThumb
          class="lf-detail-hero__thumb"
          :src="heroPhoto"
          :label="shop.name"
          :verified="Boolean(heroPhoto)"
        />
        <div class="lf-detail-hero__body">
          <span class="lf-status-pill" :data-status="shop.status">
            {{ shop.status === "open" ? "营业中" : "状态待确认" }}
          </span>
          <h1>{{ shop.name }}</h1>
          <p>{{ shop.address }}</p>
          <div class="lf-meta-row">
            <button
              v-if="!shopDistance"
              type="button"
              class="lf-meta-distance lf-meta-distance--action"
              :disabled="locating"
              @click.stop.prevent="requestLocation"
            >
              <AppIcon name="locate" :size="13" />
              {{ locating ? "定位中…" : "看离我多远" }}
            </button>
            <span v-else class="lf-meta-distance">
              <AppIcon name="locate" :size="13" />
              离我 {{ shopDistance }}
            </span>
            <span>{{ shop.region.name }}</span>
            <span>{{ shop.price_range }}</span>
            <span>{{ certificationLabel(shop.certification_status) }}</span>
          </div>
        </div>
        <div class="lf-action-row">
          <button
            class="lf-primary-button"
            type="button"
            :disabled="actionLoading !== null"
            @click="saveShop"
          >
            {{ actionLoading === "save" ? "收藏中" : "收藏店铺" }}
          </button>
          <button
            class="lf-secondary-button"
            type="button"
            :disabled="actionLoading !== null"
            @click="subscribeShop"
          >
            {{ actionLoading === "subscribe" ? "订阅中" : "订阅上新" }}
          </button>
        </div>

        <div
          v-if="shop.certification_status !== 'certified'"
          class="lf-action-row"
        >
          <button
            class="lf-secondary-button"
            type="button"
            :disabled="actionLoading !== null"
            @click="certifyShop"
          >
            {{
              actionLoading === "certify"
                ? "认证中..."
                : "申请认证店主 · ¥360/年"
            }}
          </button>
        </div>

        <p v-if="actionMessage" class="lf-form-message">
          {{ actionMessage }}
        </p>
        <p v-if="actionError" class="lf-form-message lf-form-message--error">
          {{ actionError }}
        </p>
      </section>

      <section v-if="shop.can_publish_official_updates" class="lf-section">
        <div class="lf-section__head">
          <h2>好店上新</h2>
          <span class="lf-status-pill" data-status="available">店铺官方</span>
        </div>
        <div v-if="updatesLoading" class="lf-stack">
          <div class="lf-skeleton"></div>
        </div>
        <div v-else-if="shopUpdates.length === 0" class="lf-empty">
          <span>暂无官方上新</span>
        </div>
        <div v-else class="lf-evidence-list">
          <article
            v-for="item in shopUpdates"
            :key="item.id"
            class="lf-evidence-row"
          >
            <div class="lf-official-badge">店铺官方</div>
            <strong>{{ item.title }}</strong>
            <p>{{ item.content }}</p>
            <div class="lf-meta-row">
              <span>{{ relativeTime(item.created_at) }}</span>
            </div>
          </article>
        </div>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>这家店值得看什么</h2>
          <span>稳定度 {{ Math.round(shop.stability_score) }}</span>
        </div>
        <div class="lf-shop-list">
          <RouterLink
            v-for="item in shop.featured_foods"
            :key="item.food_shop_id"
            class="lf-shop-row"
            :to="`/foods/${item.food.id}`"
          >
            <div>
              <div class="lf-food-row__title">
                <h3>{{ item.food.name }}</h3>
                <span
                  class="lf-status-pill"
                  :data-status="item.current_supply_status"
                >
                  {{ supplyLabel(item.current_supply_status) }}
                </span>
              </div>
              <p>
                {{ item.dish_evaluation_summary || item.food.local_reason }}
              </p>
              <p v-if="item.authenticity_note" class="lf-muted-line">
                {{ item.authenticity_note }}
              </p>
              <div class="lf-meta-row">
                <span>{{ signatureLabel(item.signature_level) }}</span>
                <span v-if="item.evidence_count"
                  >评价 {{ item.evidence_count }} 条</span
                >
                <span v-if="item.repeat_visit_count">
                  复访 {{ item.repeat_visit_count }} 次
                </span>
                <span>最近 {{ relativeTime(item.latest_status_at) }}</span>
              </div>
              <div v-if="item.risk_tags.length" class="lf-meta-row">
                <span v-for="tag in item.risk_tags" :key="tag">
                  {{ tag }}
                </span>
              </div>
            </div>
            <AppIcon name="chevron-right" :size="18" />
          </RouterLink>
        </div>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>真实评价</h2>
          <RouterLink class="lf-text-link" to="/evidence/new">
            补充评价
          </RouterLink>
        </div>
        <div class="lf-evidence-list">
          <article
            v-for="item in shop.recent_evidence"
            :key="item.id"
            class="lf-evidence-row"
          >
            <strong>{{ item.food_name }} · {{ item.hunter.name }}</strong>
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
          </article>
        </div>
      </section>

      <section class="lf-section">
        <div class="lf-section__head">
          <h2>到店信息</h2>
        </div>
        <div class="lf-fact-grid">
          <div>
            <span>营业时间</span>
            <strong>{{ shop.business_hours }}</strong>
          </div>
          <div>
            <span>游客化风险</span>
            <strong>{{ touristRiskLabel(shop.tourist_risk_level) }}</strong>
          </div>
          <div>
            <span>店铺类型</span>
            <strong>{{ shopTypeLabel(shop.shop_type) }}</strong>
          </div>
          <div>
            <span>最近确认</span>
            <strong>{{ relativeTime(shop.last_verified_at) }}</strong>
          </div>
          <div
            v-if="
              shop.certification_status === 'certified' && shop.certified_until
            "
          >
            <span>认证到期</span>
            <strong>{{ expiryLabel(shop.certified_until) }}</strong>
          </div>
        </div>
      </section>
    </template>
  </section>
</template>
