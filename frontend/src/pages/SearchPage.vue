<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon, { type IconName } from "@/components/AppIcon.vue";
import { searchPlaces } from "@/features/place/api";
import type { SearchItem, SearchSuggestion } from "@/entities/place/types";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const keyword = ref(typeof route.query.q === "string" ? route.query.q : "");
const category = ref(
  typeof route.query.category === "string" ? route.query.category : ""
);
const audience = ref(
  typeof route.query.audience === "string" ? route.query.audience : ""
);
const access = ref(
  typeof route.query.access === "string" ? route.query.access : ""
);
const intent = ref(
  typeof route.query.intent === "string" ? route.query.intent : ""
);
const scene = ref(
  typeof route.query.scene === "string" ? route.query.scene : ""
);
const budget = ref(
  typeof route.query.budget === "string" ? route.query.budget : ""
);
const loading = ref(false);
const error = ref<string | null>(null);
const items = ref<SearchItem[]>([]);
const fallbackItems = ref<SearchItem[]>([]);
const suggestions = ref<SearchSuggestion[]>([]);
const emptyHints = ref<SearchSuggestion[]>([]);
const recentTerms = ref<SearchSuggestion[]>([]);
const hotTerms = ref<SearchSuggestion[]>([]);
const didYouMean = ref("");
let searchTimer: number | undefined;

const categoryOptions = computed<
  Array<{ value: string; label: string; icon?: IconName }>
>(() => [
  { value: "", label: t("search.categoryAll") },
  { value: "EAT", label: t("home.categoryEat"), icon: "eat" },
  { value: "PLAY", label: t("home.categoryPlay"), icon: "play" },
  { value: "SHOOT", label: t("home.categoryShoot"), icon: "shoot" },
  { value: "REST", label: t("home.categoryRest"), icon: "rest" }
]);

const recentSearches = computed(() => [
  t("search.recentQuietCafes"),
  t("search.recentJingan"),
  t("search.recentRooftop"),
  t("search.recentLateNight")
]);

const fallbackRecentTerms = computed<SearchSuggestion[]>(() =>
  recentSearches.value.map((item) => ({
    label: item,
    value: item,
    kind: "recent",
    reason: ""
  }))
);

const quickFilters = computed(() => [
  {
    field: "audience",
    value: "foreign-friendly",
    label: t("home.audienceForeign")
  },
  { field: "access", value: "open", label: t("home.accessOpen") },
  { field: "budget", value: "free", label: t("home.budgetFree") },
  { field: "scene", value: "quiet", label: t("home.sceneQuiet") },
  { field: "intent", value: "photo", label: t("home.intentPhoto") },
  { field: "intent", value: "stay", label: t("home.intentStay") }
]);

const decisionFilters = computed(() => ({
  audience: audience.value,
  access: access.value,
  intent: intent.value,
  scene: scene.value,
  budget: budget.value,
  sort: "best-now"
}));

const visibleItems = computed(() => items.value.slice(0, 10));
const visibleFallbackItems = computed(() => fallbackItems.value.slice(0, 4));
const suggestionChips = computed(() =>
  (suggestions.value.length ? suggestions.value : hotTerms.value).slice(0, 8)
);
const recentChips = computed(() =>
  (recentTerms.value.length
    ? recentTerms.value
    : fallbackRecentTerms.value
  ).slice(0, 6)
);
const displayedItems = computed(() =>
  visibleItems.value.length ? visibleItems.value : visibleFallbackItems.value
);
const resultLabel = computed(() =>
  visibleItems.value.length
    ? t("search.trendingTitle")
    : t("search.recommendedTitle")
);

function getBadgeCopy(item: SearchItem) {
  if (item.audience_tags.includes("foreign-friendly")) {
    return t("home.audienceForeign");
  }
  if (item.verified) {
    return t("common.verified");
  }
  if (item.match_reason) {
    return item.match_reason;
  }
  return item.category;
}

async function runSearch() {
  loading.value = true;
  error.value = null;

  try {
    const response = await searchPlaces(
      keyword.value,
      category.value,
      "shanghai",
      decisionFilters.value
    );
    items.value = response.items;
    fallbackItems.value = response.fallback_items;
    suggestions.value = response.suggestions;
    emptyHints.value = response.empty_hints;
    recentTerms.value = response.recent_terms;
    hotTerms.value = response.hot_terms;
    didYouMean.value = response.did_you_mean ?? "";
  } catch (requestError) {
    error.value =
      requestError instanceof Error
        ? requestError.message
        : t("search.loadError");
  } finally {
    loading.value = false;
  }
}

function scheduleSearch() {
  if (searchTimer) {
    window.clearTimeout(searchTimer);
  }
  searchTimer = window.setTimeout(
    () => {
      void runSearch();
    },
    keyword.value.trim() ? 220 : 80
  );
}

function applyRouteQuery() {
  const query: Record<string, string> = {};
  if (keyword.value.trim()) {
    query.q = keyword.value.trim();
  }
  if (category.value) {
    query.category = category.value;
  }
  if (audience.value) {
    query.audience = audience.value;
  }
  if (access.value) {
    query.access = access.value;
  }
  if (intent.value) {
    query.intent = intent.value;
  }
  if (scene.value) {
    query.scene = scene.value;
  }
  if (budget.value) {
    query.budget = budget.value;
  }
  void router.replace({ path: "/search", query });
}

function applySuggestion(option: SearchSuggestion) {
  const value = normalizeSuggestionValue(option);
  if (option.kind === "category") {
    if (["EAT", "PLAY", "SHOOT", "REST"].includes(value)) {
      category.value = value;
    } else {
      keyword.value = value;
    }
  } else if (option.kind === "audience") {
    audience.value = value === "foreign-friendly" ? value : "";
    if (!audience.value) keyword.value = value;
  } else if (option.kind === "access") {
    if (["open", "walk", "nearby", "no-reservation"].includes(value)) {
      access.value = value;
    } else {
      keyword.value = value;
    }
  } else if (option.kind === "intent") {
    if (["photo", "stay"].includes(value)) {
      intent.value = value;
    } else {
      keyword.value = value;
    }
  } else if (option.kind === "scene") {
    if (value === "quiet") {
      scene.value = value;
    } else {
      keyword.value = value;
    }
  } else if (option.kind === "budget") {
    if (["free", "low", "mid", "high"].includes(value)) {
      budget.value = value;
    } else {
      keyword.value = value;
    }
  } else {
    keyword.value = value;
  }
  applyRouteQuery();
}

function normalizeSuggestionValue(option: SearchSuggestion) {
  const raw = option.value.trim();
  const normalized = raw.toLowerCase();
  const map: Record<string, string> = {
    外籍友好: "foreign-friendly",
    外国人: "foreign-friendly",
    foreigner: "foreign-friendly",
    foreign: "foreign-friendly",
    expat: "foreign-friendly",
    英文友好: "foreign-friendly",
    language: "foreign-friendly",
    当前开放: "open",
    营业: "open",
    步行可达: "walk",
    附近: "nearby",
    无需预约: "no-reservation",
    不用预约: "no-reservation",
    适合拍照: "photo",
    拍照: "photo",
    适合久坐: "stay",
    久坐: "stay",
    安静: "quiet",
    低预算: "low",
    免费: "free",
    吃: "EAT",
    eat: "EAT",
    玩: "PLAY",
    play: "PLAY",
    拍: "SHOOT",
    shoot: "SHOOT",
    躺: "REST",
    rest: "REST"
  };
  return map[raw] ?? map[normalized] ?? raw;
}

function getFilterValue(field: string) {
  switch (field) {
    case "audience":
      return audience.value;
    case "access":
      return access.value;
    case "intent":
      return intent.value;
    case "scene":
      return scene.value;
    case "budget":
      return budget.value;
    default:
      return "";
  }
}

function setFilterValue(field: string, value: string) {
  switch (field) {
    case "audience":
      audience.value = value;
      break;
    case "access":
      access.value = value;
      break;
    case "intent":
      intent.value = value;
      break;
    case "scene":
      scene.value = value;
      break;
    case "budget":
      budget.value = value;
      break;
  }
}

function toggleQuickFilter(field: string, value: string) {
  setFilterValue(field, getFilterValue(field) === value ? "" : value);
  applyRouteQuery();
}

watch(
  () => route.query,
  (query) => {
    keyword.value = typeof query.q === "string" ? query.q : "";
    category.value = typeof query.category === "string" ? query.category : "";
    audience.value = typeof query.audience === "string" ? query.audience : "";
    access.value = typeof query.access === "string" ? query.access : "";
    intent.value = typeof query.intent === "string" ? query.intent : "";
    scene.value = typeof query.scene === "string" ? query.scene : "";
    budget.value = typeof query.budget === "string" ? query.budget : "";
  },
  { immediate: true }
);

watch(
  () => [
    keyword.value,
    category.value,
    audience.value,
    access.value,
    intent.value,
    scene.value,
    budget.value
  ],
  scheduleSearch,
  { immediate: true }
);

onBeforeUnmount(() => {
  if (searchTimer) {
    window.clearTimeout(searchTimer);
  }
});
</script>

<template>
  <section class="search-screen">
    <div class="search-screen__topbar search-screen__topbar--shell">
      <span class="search-screen__brand-action">
        <AppIcon name="search" :size="18" />
      </span>
      <h2>DianZhu</h2>
      <button
        type="button"
        class="search-screen__brand-action"
        :aria-label="t('home.filterTitle')"
        @click="toggleQuickFilter('audience', 'foreign-friendly')"
      >
        <AppIcon name="filter" :size="18" />
      </button>
    </div>

    <div class="search-screen__box">
      <input
        v-model="keyword"
        type="search"
        class="search-screen__input"
        :placeholder="t('search.placeholder')"
        @keydown.enter="applyRouteQuery"
      />
    </div>

    <section v-if="suggestionChips.length || didYouMean" class="search-section">
      <div class="search-section__label">{{ t("search.suggestedTitle") }}</div>
      <div class="search-history">
        <button
          v-if="didYouMean"
          type="button"
          class="search-history__item search-category-card--active"
          @click="
            keyword = didYouMean;
            applyRouteQuery();
          "
        >
          <span>{{ didYouMean }}</span>
        </button>
        <button
          v-for="item in suggestionChips"
          :key="`${item.kind}-${item.value}`"
          type="button"
          class="search-history__item"
          @click="applySuggestion(item)"
        >
          <span>{{ item.label }}</span>
        </button>
      </div>
    </section>

    <section class="search-section">
      <div class="search-section__label">{{ t("search.recentTitle") }}</div>
      <div class="search-history">
        <button
          v-for="item in recentChips"
          :key="`${item.kind}-${item.value}`"
          type="button"
          class="search-history__item"
          @click="applySuggestion(item)"
        >
          <AppIcon name="refresh" :size="14" />
          <span>{{ item.label }}</span>
        </button>
      </div>
    </section>

    <section class="search-section">
      <div class="search-categories">
        <button
          v-for="option in categoryOptions.slice(1)"
          :key="option.value"
          type="button"
          class="search-category-card"
          :class="{ 'search-category-card--active': category === option.value }"
          @click="
            category = option.value;
            applyRouteQuery();
          "
        >
          <span class="search-category-card__icon">
            <AppIcon v-if="option.icon" :name="option.icon" :size="20" />
          </span>
          <strong>{{ option.label }}</strong>
        </button>
      </div>
    </section>

    <section class="search-section">
      <div class="search-history">
        <button
          v-for="option in quickFilters"
          :key="`${option.field}-${option.value}`"
          type="button"
          class="search-history__item"
          :class="{
            'search-category-card--active':
              getFilterValue(option.field) === option.value
          }"
          @click="toggleQuickFilter(option.field, option.value)"
        >
          <span>{{ option.label }}</span>
        </button>
      </div>
    </section>

    <section class="search-section">
      <div class="search-section__label">{{ resultLabel }}</div>

      <p v-if="loading" class="muted">{{ t("search.loading") }}</p>
      <p v-else-if="error" class="status-warn">{{ error }}</p>
      <div
        v-else-if="!visibleItems.length && keyword.trim()"
        class="empty-state"
      >
        <p>{{ t("search.empty") }}</p>
        <div v-if="emptyHints.length" class="search-history">
          <button
            v-for="item in emptyHints"
            :key="`${item.kind}-${item.value}`"
            type="button"
            class="search-history__item"
            @click="applySuggestion(item)"
          >
            <span>{{ item.label }}</span>
          </button>
        </div>
      </div>
      <div
        v-if="!loading && !error && displayedItems.length"
        class="search-result-list"
      >
        <RouterLink
          v-for="(item, index) in displayedItems"
          :key="item.place_id"
          :to="`/places/${item.place_id}`"
          class="search-result-card"
        >
          <div class="search-result-card__media">
            <img
              :src="item.image_url"
              :alt="item.place_name"
              class="search-result-card__image"
            />
            <span
              class="search-result-card__badge"
              :class="{
                'search-result-card__badge--verified': item.verified,
                'search-result-card__badge--surging':
                  !item.verified && index === 1
              }"
            >
              {{ getBadgeCopy(item) }}
            </span>
          </div>
          <div class="search-result-card__body">
            <h3>{{ item.place_name }}</h3>
            <div class="search-result-card__location">
              <AppIcon name="locate" :size="14" />
              <span>{{ item.district }}</span>
            </div>
            <div class="search-guide-card">
              <strong>
                <AppIcon name="verify" :size="14" />
                <span>{{ t("common.currentGuide") }}</span>
              </strong>
              <p>{{ item.list_note }}</p>
            </div>
            <div class="tag-row">
              <span
                v-for="tag in item.highlight_tags.slice(0, 3)"
                :key="tag"
                class="tag-chip"
              >
                {{ tag }}
              </span>
              <span v-if="!item.highlight_tags.length" class="tag-chip">
                {{ item.category }}
              </span>
            </div>
          </div>
        </RouterLink>
      </div>
      <div v-else-if="!loading && !error" class="empty-state">
        <p>{{ t("search.empty") }}</p>
      </div>
    </section>
  </section>
</template>
