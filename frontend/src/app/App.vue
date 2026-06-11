<script setup lang="ts">
import { computed, watch } from "vue";
import { RouterLink, RouterView, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import InstallPromptBanner from "@/components/InstallPromptBanner.vue";
import { useAppStore } from "@/store/app";

const route = useRoute();
const { locale } = useI18n();
const appStore = useAppStore();
const primaryRouteNames = new Set([
  "local-food-home",
  "discover",
  "evidence-new",
  "profile-saved",
  "profile-subscriptions",
  "profile",
  "profile-settings"
]);
const localFoodRouteNames = new Set([
  "local-food-home",
  "local-food-region",
  "search",
  "food-detail",
  "shop-detail",
  "discover",
  "evidence-new",
  "profile",
  "profile-saved",
  "profile-subscriptions",
  "profile-settings"
]);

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
    label: "在地",
    icon: "eat",
    active:
      route.name === "local-food-home" || route.name === "local-food-region"
  },
  {
    to: "/discover",
    label: "发现",
    icon: "shield",
    active: route.name === "discover" || route.name === "evidence-new"
  },
  {
    to: "/profile",
    label: "我的",
    icon: "profile",
    active:
      route.name === "profile" ||
      route.name === "profile-saved" ||
      route.name === "profile-subscriptions" ||
      route.name === "profile-settings"
  }
]);

const shellClassName = computed(() =>
  localFoodRouteNames.has(String(route.name ?? ""))
    ? "app-shell app-shell--local-food"
    : "app-shell"
);

const deviceClassName = computed(() =>
  localFoodRouteNames.has(String(route.name ?? ""))
    ? "app-device app-device--local-food"
    : "app-device"
);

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

      <InstallPromptBanner />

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
