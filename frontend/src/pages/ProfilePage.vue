<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import { getProfileSummary } from "@/features/profile/api";
import { useSessionStore } from "@/store/session";

const { t } = useI18n();
const sessionStore = useSessionStore();
const loading = ref(false);
const error = ref<string | null>(null);

const profile = computed(() => sessionStore.profile);

const statCards = computed(() => [
  {
    label: t("profile.statArrivalCount"),
    value: profile.value?.arrival_count ?? 0,
    subtitle: "到场地点 / Verified",
    icon: "verify" as IconName
  },
  {
    label: t("profile.statLordCount"),
    value: profile.value?.lord_count ?? 0,
    subtitle: "我的领地 / Territories",
    icon: "map" as IconName
  },
  {
    label: t("profile.statTagCount"),
    value: profile.value?.tag_count ?? 0,
    subtitle: "参与标签 / Consensus",
    icon: "book" as IconName
  },
  {
    label: t("profile.statSavedPlaceCount"),
    value: profile.value?.saved_place_count ?? 0,
    subtitle: "收藏地点 / Saved",
    icon: "bookmark" as IconName
  }
]);

const entryCards = computed<
  Array<{ title: string; subtitle: string; to: string; icon: IconName }>
>(() => [
  {
    title: t("profile.arrivals"),
    subtitle: t("profile.listArrivalsSubtitle"),
    to: "/profile/arrivals",
    icon: "refresh"
  },
  {
    title: t("profile.lords"),
    subtitle: t("profile.listLordsSubtitle"),
    to: "/profile/lords",
    icon: "book"
  },
  {
    title: t("profile.savedPlaces"),
    subtitle: t("profile.listSavedSubtitle"),
    to: "/profile/saved-places",
    icon: "bookmark"
  },
  {
    title: t("profile.settings"),
    subtitle: t("profile.settingsSubtitle"),
    to: "/profile/settings",
    icon: "settings"
  }
]);

async function loadProfile() {
  loading.value = true;
  error.value = null;

  try {
    const response = await getProfileSummary();
    sessionStore.setProfile(response);
  } catch (requestError) {
    error.value =
      requestError instanceof Error
        ? requestError.message
        : t("profile.profileLoadFailed");
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  if (!profile.value) {
    void loadProfile();
  }
});
</script>

<template>
  <section class="profile-screen">
    <div class="profile-topbar">
      <span class="search-screen__brand-action">
        <AppIcon name="search" :size="18" />
      </span>
      <h2>DianZhu</h2>
      <button
        type="button"
        class="search-screen__brand-action"
        :aria-label="t('home.filterTitle')"
      >
        <AppIcon name="filter" :size="18" />
      </button>
    </div>

    <article class="profile-hero-card">
      <p v-if="loading" class="muted">{{ t("common.loading") }}</p>
      <p v-else-if="error" class="status-warn">{{ error }}</p>
      <template v-else-if="profile">
        <div class="profile-hero-card__avatar">
          <img
            v-if="profile.avatar_url"
            :src="profile.avatar_url"
            :alt="profile.nickname"
          />
          <span v-else>{{ profile.nickname.slice(0, 1) }}</span>
          <span class="profile-hero-card__verified">✓</span>
        </div>
        <h2>{{ profile.nickname }}</h2>
        <p>{{ profile.bio || t("profile.subtitle") }}</p>
        <div class="profile-hero-card__meta">
          <span class="profile-hero-card__meta-item">
            <AppIcon name="locate" :size="14" />
            <span>{{ profile.city_code || t("common.unknown") }}</span>
          </span>
          <span>•</span>
          <span class="profile-hero-card__locale-chip">
            <AppIcon name="globe" :size="14" />
            <span>{{ profile.preferred_language || "zh-CN" }}</span>
          </span>
        </div>
      </template>
      <p v-else class="muted">{{ t("profile.noProfile") }}</p>
    </article>

    <section class="profile-stat-grid">
      <article
        v-for="card in statCards"
        :key="card.label"
        class="profile-stat-card"
      >
        <span>{{ card.label }}</span>
        <small>{{ card.subtitle }}</small>
        <div class="profile-stat-card__foot">
          <strong>{{ card.value }}</strong>
          <span class="profile-stat-card__icon">
            <AppIcon :name="card.icon" :size="18" />
          </span>
        </div>
      </article>
    </section>

    <section class="profile-entry-list">
      <RouterLink
        v-for="card in entryCards"
        :key="card.to"
        :to="card.to"
        class="profile-entry-item"
      >
        <span class="profile-entry-item__icon">
          <AppIcon :name="card.icon" :size="18" />
        </span>
        <div>
          <strong>{{ card.title }}</strong>
          <p>{{ card.subtitle }}</p>
        </div>
        <span class="profile-entry-item__chevron">
          <AppIcon name="chevron-right" :size="16" />
        </span>
      </RouterLink>
    </section>

    <article class="profile-pro-card">
      <div>
        <strong>{{ t("profile.proTitle") }}</strong>
        <p>{{ t("profile.proCopy") }}</p>
      </div>
      <button type="button" class="button button--ghost">
        {{ t("common.viewAll") }}
      </button>
    </article>
  </section>
</template>
