<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import { fetchJson } from "@/services/http";
import { SUPPORTED_LOCALES, useAppStore } from "@/store/app";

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

const appStore = useAppStore();

const profile = ref<ProfileSummary | null>(null);
const saving = ref(false);
const error = ref<string | null>(null);
const success = ref<string | null>(null);
const selectedLocale = ref(appStore.locale);
const proximityVerify = ref(true);

const localeOptions = SUPPORTED_LOCALES;

async function savePreferences() {
  saving.value = true;
  error.value = null;
  success.value = null;

  try {
    const response = await fetchJson<ProfileSummary>("/api/v1/profile/me", {
      method: "PATCH",
      body: JSON.stringify({ preferred_language: selectedLocale.value })
    });
    profile.value = response;
    appStore.setLocale(selectedLocale.value);
    success.value = "偏好已保存。";
  } catch (requestError) {
    error.value =
      requestError instanceof Error ? requestError.message : "设置保存失败。";
  } finally {
    saving.value = false;
  }
}

onMounted(async () => {
  try {
    const response = await fetchJson<ProfileSummary>("/api/v1/profile/me");
    profile.value = response;
  } catch {
    // ignore
  }
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-detail-topbar">
      <RouterLink class="lf-icon-button" to="/profile" aria-label="返回">
        <AppIcon name="arrow-left" :size="18" />
      </RouterLink>
      <div>
        <p class="lf-kicker">我的本地食物</p>
        <h1>偏好设置</h1>
      </div>
      <span class="lf-icon-button" aria-hidden="true"></span>
    </header>

    <section class="lf-detail-hero">
      <div class="lf-profile-head">
        <div class="lf-profile-avatar">
          <img
            v-if="profile?.avatar_url"
            :src="profile.avatar_url"
            :alt="profile.nickname"
          />
          <span v-else>{{ profile?.nickname?.slice(0, 1) || "U" }}</span>
        </div>
        <div>
          <h1>{{ profile?.nickname || "User" }}</h1>
          <p>持续提交真实到店评价，提升猎人权重和可信度显示。</p>
        </div>
      </div>
      <div class="lf-meta-row">
        <span>猎人权重 {{ profile?.user_weight ?? 0 }}</span>
        <span>{{ profile?.city_code || "城市待设置" }}</span>
      </div>
    </section>

    <section class="lf-section">
      <div class="lf-section__head">
        <h2>偏好</h2>
      </div>
      <div class="lf-stack">
        <label class="lf-setting-row lf-setting-row--select">
          <span class="lf-row-icon">
            <AppIcon name="globe" :size="18" />
          </span>
          <div class="lf-setting-row__body">
            <h3>语言</h3>
            <p>界面与内容的展示语言。</p>
          </div>
          <span class="lf-setting-row__value">
            {{
              localeOptions.find((item) => item.value === selectedLocale)?.label
            }}
            <AppIcon name="chevron-right" :size="16" />
          </span>
          <select
            v-model="selectedLocale"
            class="lf-setting-row__native-select"
            aria-label="语言"
            @change="savePreferences"
          >
            <option
              v-for="item in localeOptions"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </option>
          </select>
        </label>

        <RouterLink class="lf-setting-row" to="/profile/subscriptions">
          <span class="lf-row-icon">
            <AppIcon name="bell" :size="18" />
          </span>
          <div class="lf-setting-row__body">
            <h3>通知</h3>
            <p>关注的食物和店铺有状态变化时接收提醒。</p>
          </div>
          <AppIcon name="chevron-right" :size="16" />
        </RouterLink>
      </div>
    </section>

    <section class="lf-section">
      <div class="lf-section__head">
        <h2>隐私与安全</h2>
      </div>
      <div class="lf-stack">
        <div class="lf-setting-row">
          <span class="lf-row-icon">
            <AppIcon name="locate" :size="18" />
          </span>
          <div class="lf-setting-row__body">
            <h3>定位服务</h3>
            <p>用于验证到店位置，仅在提交真实评价时使用。</p>
          </div>
          <AppIcon name="chevron-right" :size="16" />
        </div>

        <div class="lf-setting-row">
          <span class="lf-row-icon">
            <AppIcon name="bluetooth" :size="18" />
          </span>
          <div class="lf-setting-row__body">
            <h3>近距离验证</h3>
            <p>到店时通过蓝牙辅助确认位置真实性。</p>
          </div>
          <button
            type="button"
            class="lf-toggle"
            role="switch"
            :aria-checked="proximityVerify"
            :class="{ 'is-active': proximityVerify }"
            @click="proximityVerify = !proximityVerify"
          >
            <span></span>
          </button>
        </div>

        <div class="lf-setting-row">
          <span class="lf-row-icon">
            <AppIcon name="shield" :size="18" />
          </span>
          <div class="lf-setting-row__body">
            <h3>数据管理</h3>
            <p>查看和导出你的真实评价记录和个人数据。</p>
          </div>
          <AppIcon name="chevron-right" :size="16" />
        </div>
      </div>
    </section>

    <p v-if="error" class="lf-form-message lf-form-message--error">
      {{ error }}
    </p>
    <p v-if="success" class="lf-form-message">{{ success }}</p>
  </section>
</template>
