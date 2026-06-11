<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import {
  createSubscription,
  deleteSubscription,
  listSubscriptions
} from "@/features/local-food/api";
import type {
  LocalFoodTargetType,
  SubscriptionItem,
  SubscriptionType
} from "@/entities/local-food/types";

const router = useRouter();
const items = ref<SubscriptionItem[]>([]);
const loading = ref(true);
const error = ref("");
const message = ref("");
const deletingId = ref<number | null>(null);
const creatingRegion = ref(false);

function targetHref(item: SubscriptionItem) {
  const routes: Record<LocalFoodTargetType, string> = {
    food_item: `/foods/${item.target_id}`,
    shop: `/shops/${item.target_id}`,
    region: `/regions/${item.target_id}`
  };
  return routes[item.target_type];
}

function subscriptionLabel(type: SubscriptionType) {
  const labels: Record<SubscriptionType, string> = {
    food_supply_status: "上市/售罄提醒",
    shop_updates: "店铺上新",
    region_seasonal: "城市当季清单"
  };
  return labels[type];
}

function targetLabel(targetType: LocalFoodTargetType) {
  const labels: Record<LocalFoodTargetType, string> = {
    food_item: "食物",
    shop: "店铺",
    region: "城市"
  };
  return labels[targetType];
}

async function loadItems() {
  loading.value = true;
  error.value = "";
  message.value = "";
  try {
    const response = await listSubscriptions();
    items.value = response.items;
  } catch {
    error.value = "订阅提醒暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

async function removeItem(item: SubscriptionItem) {
  deletingId.value = item.id;
  error.value = "";
  message.value = "";
  try {
    await deleteSubscription(item.id);
    items.value = items.value.filter((current) => current.id !== item.id);
    message.value = "已关闭这条提醒。";
  } catch {
    error.value = "关闭提醒失败，请稍后再试。";
  } finally {
    deletingId.value = null;
  }
}

async function subscribeSuzhouSeasonal() {
  creatingRegion.value = true;
  error.value = "";
  message.value = "";
  try {
    const created = await createSubscription({
      subscription_type: "region_seasonal",
      target_type: "region",
      target_id: 310500
    });
    const exists = items.value.some((item) => item.id === created.id);
    if (!exists) {
      items.value = [created, ...items.value];
    }
    message.value = "已订阅苏州当季清单。";
  } catch {
    error.value = "创建城市订阅失败，请稍后再试。";
  } finally {
    creatingRegion.value = false;
  }
}

onMounted(() => {
  void loadItems();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-detail-topbar">
      <button class="lf-icon-button" type="button" @click="router.back()">
        <AppIcon name="arrow-left" :size="20" />
      </button>
      <RouterLink class="lf-text-link" to="/profile">返回我的</RouterLink>
    </header>

    <section class="lf-detail-hero">
      <span class="lf-type-pill">订阅</span>
      <h1>供应和上新提醒</h1>
      <p>只跟进明确对象：某道食物、某家店，或一个城市的当季清单。</p>
      <button
        class="lf-secondary-button"
        type="button"
        :disabled="creatingRegion"
        @click="subscribeSuzhouSeasonal"
      >
        {{ creatingRegion ? "订阅中" : "订阅苏州当季清单" }}
      </button>
    </section>

    <p v-if="message" class="lf-form-message">{{ message }}</p>
    <p v-if="error" class="lf-form-message lf-form-message--error">
      {{ error }}
    </p>

    <div v-if="loading" class="lf-stack">
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <section v-else-if="items.length" class="lf-section">
      <div class="lf-section__head">
        <h2>正在提醒</h2>
        <span>{{ items.length }} 条</span>
      </div>
      <div class="lf-stack">
        <article v-for="item in items" :key="item.id" class="lf-relation-row">
          <RouterLink class="lf-relation-row__main" :to="targetHref(item)">
            <div class="lf-food-row__title">
              <h3>{{ item.label }}</h3>
              <span class="lf-type-pill">
                {{ subscriptionLabel(item.subscription_type) }}
              </span>
            </div>
            <p>{{ item.subtitle }}</p>
            <div class="lf-meta-row">
              <span>{{ targetLabel(item.target_type) }}</span>
              <span>{{
                item.notify_channel === "in_app"
                  ? "站内提醒"
                  : item.notify_channel
              }}</span>
              <span>{{
                item.status === "active" ? "已开启" : item.status
              }}</span>
            </div>
          </RouterLink>
          <button
            class="lf-danger-button"
            type="button"
            :disabled="deletingId === item.id"
            @click="removeItem(item)"
          >
            {{ deletingId === item.id ? "关闭中" : "关闭提醒" }}
          </button>
        </article>
      </div>
    </section>

    <section v-else class="lf-empty">
      <strong>还没有开启提醒。</strong>
      <p>从食物或店铺详情订阅，系统会把供应变化放到这里。</p>
      <RouterLink class="lf-primary-button" to="/">回到在地首页</RouterLink>
    </section>
  </section>
</template>
