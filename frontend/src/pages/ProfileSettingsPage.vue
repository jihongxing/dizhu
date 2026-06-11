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
  <section class="settings-screen">
    <div class="settings-screen__topbar">
      <RouterLink
        to="/profile"
        class="search-screen__icon"
        aria-label="返回"
      >
        <AppIcon name="arrow-left" :size="18" />
      </RouterLink>
      <h2>偏好设置</h2>
      <span></span>
    </div>

    <article class="settings-account-card">
      <div class="settings-account-card__avatar">
        {{ profile?.nickname?.slice(0, 1) || "U" }}
      </div>
      <div class="settings-account-card__body">
        <strong>{{ profile?.nickname || "User" }}</strong>
        <p>Standard</p>
        <small>Verified</small>
      </div>
      <button type="button" class="button button--ghost">
        管理
      </button>
    </article>

    <article class="settings-promo-card">
      <strong>猎人权升级</strong>
      <p>持续提交真实到店评价可以提升猎人权重，获得更高可信度显示。</p>
    </article>

    <section class="settings-group">
      <div class="search-section__label">偏好</div>
      <article class="settings-list-card">
        <label class="settings-list-item settings-list-item--select">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="globe" :size="18" />
              <span>语言</span>
            </strong>
          </div>
          <span class="settings-list-item__value">
            {{
              localeOptions.find((item) => item.value === selectedLocale)?.label
            }}
            <AppIcon name="chevron-right" :size="16" />
          </span>
          <select
            v-model="selectedLocale"
            class="settings-list-item__native-select"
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

        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="bell" :size="18" />
              <span>通知</span>
            </strong>
            <p>关注的食物和店铺有状态变化时接收提醒。</p>
          </div>
          <span class="settings-list-item__chevron">
            <AppIcon name="chevron-right" :size="16" />
          </span>
        </div>
      </article>
    </section>

    <section class="settings-group">
      <div class="search-section__label">隐私与安全</div>
      <article class="settings-list-card">
        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="locate" :size="18" />
              <span>定位服务</span>
            </strong>
            <p>用于验证到店位置，仅在提交真实评价时使用。</p>
          </div>
          <span class="settings-list-item__chevron">
            <AppIcon name="chevron-right" :size="16" />
          </span>
        </div>

        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="bluetooth" :size="18" />
              <span>近距离验证</span>
            </strong>
            <p>到店时通过蓝牙辅助确认位置真实性。</p>
          </div>
          <button type="button" class="toggle-switch toggle-switch--active">
            <span></span>
          </button>
        </div>

        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="shield" :size="18" />
              <span>数据管理</span>
            </strong>
            <p>查看和导出你的真实评价记录和个人数据。</p>
          </div>
          <span class="settings-list-item__chevron">
            <AppIcon name="chevron-right" :size="16" />
          </span>
        </div>
      </article>
    </section>

    <div class="inline-actions settings-save-actions">
      <button
        type="button"
        class="button button--primary-emerald"
        :disabled="saving"
        @click="savePreferences"
      >
        {{ saving ? "保存中..." : "保存偏好" }}
      </button>
    </div>

    <p v-if="error" class="status-warn">{{ error }}</p>
    <p v-if="success" class="status-ok">{{ success }}</p>
  </section>
</template>
