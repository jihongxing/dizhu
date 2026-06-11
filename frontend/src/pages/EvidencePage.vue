<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { listDiscoveryLeads } from "@/features/local-food/api";
import type { DiscoveryLeadItem } from "@/entities/local-food/types";

const items = ref<DiscoveryLeadItem[]>([]);
const loading = ref(true);
const error = ref("");
const activeType = ref("");

const leadTypes = [
  { value: "", label: "全部" },
  { value: "new_dish", label: "新菜" },
  { value: "new_shop", label: "新店" },
  { value: "status_change", label: "状态变化" },
  { value: "repeat_visit", label: "复访" },
  { value: "official_update_pending_verification", label: "官方待验证" }
];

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

function relativeTime(value?: string) {
  if (!value) {
    return "待确认";
  }
  const date = new Date(value);
  const diff = Date.now() - date.getTime();
  const hours = Math.max(1, Math.round(diff / 1000 / 60 / 60));
  return hours < 24 ? `${hours} 小时前` : `${Math.round(hours / 24)} 天前`;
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

function recommendationLabel(value: string) {
  const labels: Record<string, string> = {
    recommend: "推荐",
    neutral: "中立",
    not_recommend: "不推荐"
  };
  return labels[value] ?? "待判断";
}

async function loadDiscovery() {
  loading.value = true;
  error.value = "";
  try {
    const response = await listDiscoveryLeads({
      type: activeType.value,
      limit: 30
    });
    items.value = response.items;
  } catch {
    error.value = "发现线索暂时加载失败。";
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadDiscovery();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-topbar">
      <div>
        <p class="lf-kicker">发现</p>
        <h1>猎人的新菜新店线索</h1>
        <p class="lf-topbar__summary">
          这里不做泛探店流，只收集和食物、店铺、供应状态有关的真实线索。
        </p>
      </div>
      <RouterLink
        class="lf-icon-button"
        to="/evidence/new"
        aria-label="发布真实评价"
      >
        +
      </RouterLink>
    </header>

    <div class="lf-segmented" aria-label="发现类型">
      <button
        v-for="item in leadTypes"
        :key="item.value"
        type="button"
        :class="{ 'is-active': activeType === item.value }"
        @click="
          activeType = item.value;
          loadDiscovery();
        "
      >
        {{ item.label }}
      </button>
    </div>

    <div v-if="loading" class="lf-stack">
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <div v-else-if="error" class="lf-empty">
      <strong>{{ error }}</strong>
      <button class="lf-primary-button" type="button" @click="loadDiscovery">
        重新加载
      </button>
    </div>

    <div v-else-if="items.length === 0" class="lf-empty">
      <strong>这个范围还没有发现线索。</strong>
      <p>发布真实评价后，会在这里形成新菜、新店或状态变化线索。</p>
      <RouterLink class="lf-primary-button" to="/evidence/new">
        发布真实评价
      </RouterLink>
    </div>

    <div v-else class="lf-evidence-list">
      <RouterLink
        v-for="item in items"
        :key="item.id"
        class="lf-evidence-row"
        :to="
          item.food
            ? `/foods/${item.food.id}`
            : item.shop
              ? `/shops/${item.shop.id}`
              : '/'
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
          <span v-if="item.shop">{{ item.shop.name }}</span>
          <span v-if="item.recommendation">
            {{ recommendationLabel(item.recommendation) }}
          </span>
          <span v-if="item.status">{{ supplyLabel(item.status) }}</span>
        </div>
      </RouterLink>
    </div>
  </section>
</template>
