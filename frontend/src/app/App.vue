<script setup lang="ts">
import { computed, watch } from "vue";
import { RouterLink, RouterView, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import { useAppStore } from "@/store/app";

const route = useRoute();
const { t, locale } = useI18n();
const appStore = useAppStore();
const primaryRouteNames = new Set(["map-home", "search", "profile"]);

watch(
  () => appStore.locale,
  (value) => {
    locale.value = value;
    document.documentElement.lang = value;
  },
  { immediate: true }
);

const navItems = computed<
  Array<{ to: string; label: string; icon: IconName; active: boolean }>
>(() => [
  {
    to: "/",
    label: t("nav.map"),
    icon: "map",
    active: route.name === "map-home"
  },
  {
    to: "/search",
    label: t("nav.search"),
    icon: "search",
    active: route.name === "search"
  },
  {
    to: "/profile",
    label: t("nav.profile"),
    icon: "profile",
    active: route.name === "profile"
  }
]);

const shellClassName = computed(() => {
  if (route.name === "place-detail") {
    return "app-shell app-shell--detail";
  }
  if (route.name === "map-home") {
    return "app-shell app-shell--map";
  }
  return "app-shell";
});

const deviceClassName = computed(() => {
  if (route.name === "map-home") {
    return "app-device app-device--map";
  }
  if (route.name === "search") {
    return "app-device app-device--search";
  }
  if (route.name === "place-detail") {
    return "app-device app-device--detail";
  }
  if (route.name === "profile-settings") {
    return "app-device app-device--settings";
  }
  if (
    route.name === "profile" ||
    route.name === "profile-arrivals" ||
    route.name === "profile-lords" ||
    route.name === "profile-saved-places"
  ) {
    return "app-device app-device--profile";
  }
  return "app-device";
});

const showPrimaryNav = computed(() =>
  primaryRouteNames.has(String(route.name ?? ""))
);
</script>

<template>
  <div :class="shellClassName">
    <div :class="deviceClassName">
      <main class="app-main">
        <RouterView />
      </main>

      <nav v-if="showPrimaryNav" class="tabbar" aria-label="Primary">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="tabbar__item"
          :class="{ 'tabbar__item--active': item.active }"
        >
          <span class="tabbar__icon">
            <AppIcon :name="item.icon" :size="18" />
          </span>
          <span>{{ item.label }}</span>
        </RouterLink>
      </nav>
    </div>
  </div>
</template>
