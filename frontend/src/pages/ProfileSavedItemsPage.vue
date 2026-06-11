<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import { listSavedItems, unsaveItem } from "@/features/local-food/api";
import type {
  LocalFoodTargetType,
  SavedItem
} from "@/entities/local-food/types";

const router = useRouter();
const items = ref<SavedItem[]>([]);
const loading = ref(true);
const error = ref("");
const removingId = ref<number | null>(null);

function targetHref(item: SavedItem) {
  const routes: Record<LocalFoodTargetType, string> = {
    food_item: `/foods/${item.target_id}`,
    shop: `/shops/${item.target_id}`,
    region: `/regions/${item.target_id}`
  };
  return routes[item.target_type];
}

function targetLabel(targetType: LocalFoodTargetType) {
  const labels: Record<LocalFoodTargetType, string> = {
    food_item: "食物",
    shop: "店铺",
    region: "城市"
  };
  return labels[targetType];
}

function statusLabel(status?: string) {
  const labels: Record<string, string> = {
    available: "今日可吃",
    coming_soon: "即将上市",
    sold_out_today: "今日售罄",
    season_ended: "已过季",
    temporarily_unavailable: "暂不可吃",
    open: "营业中",
    verified: "已验证",
    draft: "待验证",
    city: "城市清单"
  };
  return status ? (labels[status] ?? status) : "已收藏";
}

async function loadItems() {
  loading.value = true;
  error.value = "";
  try {
    const response = await listSavedItems();
    items.value = response.items;
  } catch {
    error.value = "收藏清单暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

async function removeItem(item: SavedItem) {
  removingId.value = item.id;
  error.value = "";
  try {
    await unsaveItem(item.target_type, item.target_id);
    items.value = items.value.filter((current) => current.id !== item.id);
  } catch {
    error.value = "取消收藏失败，请稍后再试。";
  } finally {
    removingId.value = null;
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
      <span class="lf-type-pill">收藏</span>
      <h1>食物和店铺清单</h1>
      <p>把想吃、想查证或准备带朋友去的线索放在这里。</p>
    </section>

    <div v-if="loading" class="lf-stack">
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <div v-else-if="error" class="lf-empty">
      <strong>{{ error }}</strong>
      <button class="lf-primary-button" type="button" @click="loadItems">
        重新加载
      </button>
    </div>

    <section v-else-if="items.length" class="lf-section">
      <div class="lf-section__head">
        <h2>已收藏</h2>
        <span>{{ items.length }} 条</span>
      </div>
      <div class="lf-stack">
        <article v-for="item in items" :key="item.id" class="lf-relation-row">
          <RouterLink class="lf-relation-row__main" :to="targetHref(item)">
            <div class="lf-food-row__title">
              <h3>{{ item.label }}</h3>
              <span class="lf-status-pill" :data-status="item.status">
                {{ statusLabel(item.status) }}
              </span>
            </div>
            <p>{{ item.subtitle }}</p>
            <div class="lf-meta-row">
              <span>{{ targetLabel(item.target_type) }}</span>
              <span
                >收藏于
                {{ new Date(item.created_at).toLocaleDateString() }}</span
              >
            </div>
          </RouterLink>
          <button
            class="lf-danger-button"
            type="button"
            :disabled="removingId === item.id"
            @click="removeItem(item)"
          >
            {{ removingId === item.id ? "移除中" : "取消收藏" }}
          </button>
        </article>
      </div>
    </section>

    <section v-else class="lf-empty">
      <strong>还没有收藏本地食物线索。</strong>
      <p>从食物详情或店铺详情收藏，个人中心会自动汇总。</p>
      <RouterLink class="lf-primary-button" to="/">回到在地首页</RouterLink>
    </section>
  </section>
</template>
