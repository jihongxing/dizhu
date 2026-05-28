<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import ProfilePlaceList from "@/components/ProfilePlaceList.vue";
import {
  getProfileArrivals,
  getProfileLords,
  getProfileSavedPlaces
} from "@/features/profile/api";
import type { ProfilePlaceListItem } from "@/entities/profile/types";

const props = defineProps<{
  mode: "arrivals" | "lords" | "saved";
}>();

const { t } = useI18n();
const loading = ref(false);
const error = ref<string | null>(null);
const items = ref<ProfilePlaceListItem[]>([]);

const modeTabs = computed(() => [
  { key: "arrivals", label: t("profile.arrivals"), to: "/profile/arrivals" },
  { key: "lords", label: t("profile.lords"), to: "/profile/lords" },
  { key: "saved", label: t("profile.savedPlaces"), to: "/profile/saved-places" }
]);

const content = computed(() => {
  if (props.mode === "lords") {
    return {
      title: t("profile.listLordsTitle"),
      subtitle: t("profile.listLordsSubtitle"),
      loader: getProfileLords
    };
  }

  if (props.mode === "saved") {
    return {
      title: t("profile.listSavedTitle"),
      subtitle: t("profile.listSavedSubtitle"),
      loader: getProfileSavedPlaces
    };
  }

  return {
    title: t("profile.listArrivalsTitle"),
    subtitle: t("profile.listArrivalsSubtitle"),
    loader: getProfileArrivals
  };
});

async function loadItems() {
  loading.value = true;
  error.value = null;

  try {
    items.value = await content.value.loader();
  } catch (requestError) {
    error.value =
      requestError instanceof Error
        ? requestError.message
        : "profile list failed";
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadItems();
});

watch(
  () => props.mode,
  () => {
    void loadItems();
  }
);
</script>

<template>
  <section class="profile-list-screen">
    <article class="profile-list-hero">
      <p class="eyebrow">{{ t("profile.heroEyebrow") }}</p>
      <h2>{{ content.title }}</h2>
      <p>{{ content.subtitle }}</p>

      <div class="segmented-tabs segmented-tabs--dark">
        <RouterLink
          v-for="tab in modeTabs"
          :key="tab.key"
          :to="tab.to"
          class="segmented-tabs__item"
          :class="{ 'segmented-tabs__item--active': props.mode === tab.key }"
        >
          {{ tab.label }}
        </RouterLink>
      </div>

      <div class="inline-actions inline-actions--hero-gap">
        <RouterLink class="button button--ghost" to="/profile">
          {{ t("profile.backHome") }}
        </RouterLink>
        <button type="button" class="button button--ghost" @click="loadItems">
          {{ t("common.refresh") }}
        </button>
      </div>
    </article>

    <section class="profile-list-body">
      <div class="search-section__header">
        <div class="search-section__label">
          {{ t("profile.listSectionTitle") }}
        </div>
        <span class="status-pill"
          >{{ items.length }} {{ t("profile.listCountUnit") }}</span
        >
      </div>

      <p v-if="loading" class="muted">{{ t("common.loading") }}</p>
      <p v-else-if="error" class="status-warn">{{ error }}</p>
      <ProfilePlaceList v-else :items="items" />
    </section>
  </section>
</template>
