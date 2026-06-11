<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import { fetchJson } from "@/services/http";
import { listSavedItems, listSubscriptions } from "@/features/local-food/api";

type ProfileSummary = {
  user_id: number;
  nickname: string;
  avatar_url?: string | null;
  bio?: string | null;
  city_code?: string | null;
  preferred_language?: string | null;
  arrival_count: number;
  lord_count: number;
  tag_count: number;
  saved_place_count: number;
  saved_count?: number;
  user_weight?: number;
};

const profile = ref<ProfileSummary | null>(null);
const loading = ref(false);
const relationLoading = ref(false);
const error = ref<string | null>(null);
const savedCount = ref(0);
const subscriptionCount = ref(0);

const statCards = computed(() => [
  {
    label: "线索贡献",
    value: profile.value?.arrival_count ?? profile.value?.tag_count ?? 0,
    subtitle: "真实评价和供应状态记录",
    icon: "shield" as IconName
  },
  {
    label: "收藏条目",
    value: savedCount.value,
    subtitle: "食物、店铺和城市清单",
    icon: "bookmark" as IconName
  },
  {
    label: "订阅提醒",
    value: subscriptionCount.value,
    subtitle: "上市、售罄、店铺上新",
    icon: "bell" as IconName
  },
  {
    label: "猎人权重",
    value: profile.value?.user_weight ?? 0,
    subtitle: "影响线索可信度，不影响商业排序",
    icon: "verify" as IconName
  }
]);

const primaryEntries = [
  {
    title: "发布真实评价",
    subtitle: "补充到店、供应状态和真实吃后判断",
    to: "/evidence/new",
    icon: "plus" as IconName
  },
  {
    title: "收藏食物和店铺",
    subtitle: "回看正在计划的本地食物线索",
    to: "/profile/saved",
    icon: "bookmark" as IconName
  },
  {
    title: "订阅提醒",
    subtitle: "跟进上市、售罄和店铺上新",
    to: "/profile/subscriptions",
    icon: "bell" as IconName
  },
  {
    title: "偏好设置",
    subtitle: "语言和账号偏好",
    to: "/profile/settings",
    icon: "settings" as IconName
  }
];

async function loadProfile() {
  loading.value = true;
  error.value = null;

  try {
    const response = await fetchJson<ProfileSummary>("/api/v1/profile/me");
    profile.value = response;
  } catch (requestError) {
    error.value =
      requestError instanceof Error
        ? requestError.message
        : "个人资料加载失败。";
  } finally {
    loading.value = false;
  }
}

async function loadRelations() {
  relationLoading.value = true;
  try {
    const [saved, subscriptions] = await Promise.all([
      listSavedItems(),
      listSubscriptions()
    ]);
    savedCount.value = saved.items.length;
    subscriptionCount.value = subscriptions.items.length;
  } finally {
    relationLoading.value = false;
  }
}

onMounted(() => {
  if (!profile.value) {
    void loadProfile();
  }
  void loadRelations();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-topbar">
      <div>
        <p class="lf-kicker">我的本地食物</p>
        <h1>线索、提醒和真实评价</h1>
      </div>
      <RouterLink class="lf-icon-button" to="/discover" aria-label="发现">
        <AppIcon name="map" :size="20" />
      </RouterLink>
    </header>

    <section class="lf-detail-hero">
      <p v-if="loading" class="lf-body-copy">正在同步个人资料。</p>
      <p v-else-if="error" class="lf-form-message lf-form-message--error">
        {{ error }}
      </p>
      <template v-else-if="profile">
        <div class="lf-profile-head">
          <div class="lf-profile-avatar">
            <img
              v-if="profile.avatar_url"
              :src="profile.avatar_url"
              :alt="profile.nickname"
            />
            <span v-else>{{ profile.nickname.slice(0, 1) }}</span>
          </div>
          <div>
            <h1>{{ profile.nickname }}</h1>
            <p>
              {{ profile.bio || "记录真实到店和当季供应，让下一次选择更稳。" }}
            </p>
          </div>
        </div>
        <div class="lf-meta-row">
          <span>{{ profile.city_code || "城市待设置" }}</span>
          <span>{{ profile.preferred_language || "zh-CN" }}</span>
          <span v-if="relationLoading">正在更新关系数</span>
        </div>
      </template>
      <p v-else class="lf-body-copy">还没有个人资料。</p>
    </section>

    <section class="lf-fact-grid" aria-label="个人数据">
      <div v-for="card in statCards" :key="card.label">
        <span>{{ card.label }}</span>
        <strong>{{ card.value }}</strong>
        <small class="lf-muted-line">{{ card.subtitle }}</small>
      </div>
    </section>

    <section class="lf-section">
      <div class="lf-section__head">
        <h2>继续推进</h2>
      </div>
      <div class="lf-stack">
        <RouterLink
          v-for="entry in primaryEntries"
          :key="entry.to"
          class="lf-action-link"
          :to="entry.to"
        >
          <span class="lf-row-icon">
            <AppIcon :name="entry.icon" :size="18" />
          </span>
          <div>
            <h3>{{ entry.title }}</h3>
            <p>{{ entry.subtitle }}</p>
          </div>
          <AppIcon name="chevron-right" :size="18" />
        </RouterLink>
      </div>
    </section>
  </section>
</template>
