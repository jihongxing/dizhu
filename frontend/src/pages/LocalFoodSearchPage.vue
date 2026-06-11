<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import { listRegions, searchLocalFood } from "@/features/local-food/api";
import type { RegionItem, SearchResultItem } from "@/entities/local-food/types";

const route = useRoute();
const router = useRouter();
const keyword = ref(typeof route.query.q === "string" ? route.query.q : "");
const items = ref<SearchResultItem[]>([]);
const regions = ref<RegionItem[]>([]);
const loading = ref(false);
const regionsLoading = ref(false);
const error = ref("");
let searchTimer: number | undefined;

const groupedItems = computed(() => ({
  food: items.value.filter((item) => item.type === "food_item"),
  shop: items.value.filter((item) => item.type === "shop"),
  region: items.value.filter((item) => item.type === "region")
}));

const suggestedTerms = ["苏州", "观前", "姑苏", "三虾面"];
const searchSections = ["region", "food", "shop"] as const;

function resultPath(item: SearchResultItem) {
  if (item.type === "food_item") {
    return `/foods/${item.id}`;
  }
  if (item.type === "shop") {
    return `/shops/${item.id}`;
  }
  return `/regions/${item.id}`;
}

function typeLabel(type: string) {
  const labels: Record<string, string> = {
    food_item: "食物",
    shop: "店铺",
    region: "城市/区域"
  };
  return labels[type] ?? type;
}

function sectionTitle(type: "food" | "shop" | "region") {
  const labels = {
    region: "先选城市/区域",
    food: "这里值得吃",
    shop: "可到店验证"
  };
  return labels[type];
}

async function loadRegions() {
  regionsLoading.value = true;
  try {
    const response = await listRegions();
    regions.value = response.items;
  } finally {
    regionsLoading.value = false;
  }
}

async function runSearch(nextKeyword = keyword.value) {
  keyword.value = nextKeyword;
  const query = nextKeyword.trim();
  void router.replace({ path: "/search", query: query ? { q: query } : {} });

  if (!query) {
    items.value = [];
    error.value = "";
    return;
  }

  loading.value = true;
  error.value = "";
  try {
    const response = await searchLocalFood(query);
    items.value = response.items;
  } catch {
    error.value = "搜索暂时不可用。";
  } finally {
    loading.value = false;
  }
}

watch(
  keyword,
  (value) => {
    window.clearTimeout(searchTimer);
    searchTimer = window.setTimeout(() => {
      void runSearch(value);
    }, 220);
  },
  { immediate: true }
);

onMounted(() => {
  void loadRegions();
});
</script>

<template>
  <section class="lf-page">
    <header class="lf-topbar">
      <div>
        <p class="lf-kicker">选择位置</p>
        <h1>先选城市，再看这里值得吃什么</h1>
      </div>
      <RouterLink class="lf-icon-button" to="/" aria-label="返回在地">
        <AppIcon name="arrow-left" :size="20" />
      </RouterLink>
    </header>

    <label class="lf-search-box">
      <AppIcon name="search" :size="18" />
      <input
        v-model="keyword"
        type="search"
        placeholder="搜索城市、区域、店铺或线索"
      />
    </label>

    <div v-if="!keyword.trim()" class="lf-section">
      <div class="lf-section__head">
        <h2>先从位置开始</h2>
      </div>
      <div v-if="regionsLoading" class="lf-stack">
        <div class="lf-skeleton"></div>
      </div>
      <div v-else class="lf-city-picker lf-city-picker--inline">
        <RouterLink
          v-for="item in regions"
          :key="item.id"
          class="lf-city-option"
          :to="`/regions/${item.id}`"
        >
          <strong>{{ item.name }}</strong>
          <span>{{ item.food_culture_summary || item.description }}</span>
        </RouterLink>
      </div>
    </div>

    <div v-if="!keyword.trim()" class="lf-section">
      <div class="lf-section__head">
        <h2>也可以直接查线索</h2>
      </div>
      <div class="lf-chip-row">
        <button
          v-for="term in suggestedTerms"
          :key="term"
          type="button"
          @click="runSearch(term)"
        >
          {{ term }}
        </button>
      </div>
    </div>

    <div v-else-if="loading" class="lf-stack">
      <div class="lf-skeleton"></div>
      <div class="lf-skeleton"></div>
    </div>

    <div v-else-if="error" class="lf-empty">
      <strong>{{ error }}</strong>
      <button class="lf-primary-button" type="button" @click="runSearch()">
        重新搜索
      </button>
    </div>

    <div v-else-if="items.length === 0" class="lf-empty">
      <strong>还没有找到匹配条目</strong>
      <p>
        可以换成城市、区域或店铺名。已知菜名只是辅助路径，主要入口仍是位置。
      </p>
    </div>

    <template v-else>
      <section
        v-for="section in searchSections"
        v-show="groupedItems[section].length"
        :key="section"
        class="lf-section"
      >
        <div class="lf-section__head">
          <h2>{{ sectionTitle(section) }}</h2>
          <span>{{ groupedItems[section].length }} 条</span>
        </div>

        <div class="lf-search-results">
          <RouterLink
            v-for="item in groupedItems[section]"
            :key="`${item.type}-${item.id}`"
            class="lf-search-result"
            :to="resultPath(item)"
          >
            <div>
              <div class="lf-food-row__title">
                <h3>{{ item.label }}</h3>
                <span class="lf-type-pill">{{ typeLabel(item.type) }}</span>
              </div>
              <p>{{ item.subtitle }}</p>
              <div class="lf-meta-row">
                <span v-if="item.region_name">{{ item.region_name }}</span>
                <span v-if="item.status">{{ item.status }}</span>
                <span v-for="tag in item.highlight_tags" :key="tag">
                  {{ tag }}
                </span>
              </div>
            </div>
            <AppIcon name="chevron-right" :size="18" />
          </RouterLink>
        </div>
      </section>
    </template>
  </section>
</template>
