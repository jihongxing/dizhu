<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import type { ProfilePlaceListItem } from "@/entities/profile/types";

const props = defineProps<{
  items: ProfilePlaceListItem[];
  emptyText?: string;
}>();

const { t } = useI18n();

const emptyMessage = computed(() => props.emptyText || t("common.empty"));

function normalizePlacePath(placeId: number | string) {
  return `/places/${placeId}`;
}

function formatRecordedAt(value?: string | null) {
  if (!value) {
    return null;
  }

  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
</script>

<template>
  <div v-if="items.length" class="place-results">
    <article
      v-for="item in items"
      :key="item.id"
      class="place-result-card place-result-card--stacked"
    >
      <img
        :src="
          item.image_url ||
          'https://images.unsplash.com/photo-1509042239860-f550ce710b93?auto=format&fit=crop&w=1200&q=80'
        "
        :alt="item.place_name"
        class="place-result-card__image"
      />
      <div class="place-result-card__body">
        <div class="place-result-card__head">
          <div>
            <h3>{{ item.place_name }}</h3>
            <p>
              {{ item.category || t("common.unknown") }}
              <span v-if="item.district"> · {{ item.district }}</span>
            </p>
          </div>
          <span class="badge" :class="{ 'badge--verified': item.verified }">
            {{ item.verified ? t("common.verified") : t("common.open") }}
          </span>
        </div>

        <p v-if="item.list_note">{{ item.list_note }}</p>
        <p v-if="item.current_guide_text" class="muted">
          {{ item.current_guide_text }}
        </p>

        <div class="meta-grid">
          <span v-if="item.status">{{ item.status }}</span>
          <span v-if="item.current_lord_nickname">
            {{ item.current_lord_nickname }}
          </span>
          <span v-if="item.relation_label">
            {{ t("profile.roleLabel") }}：{{ item.relation_label }}
          </span>
          <span v-if="formatRecordedAt(item.recorded_at)">
            {{ t("profile.recordedAt") }}：{{
              formatRecordedAt(item.recorded_at)
            }}
          </span>
        </div>

        <div class="inline-actions">
          <RouterLink
            class="button button--ghost"
            :to="normalizePlacePath(item.place_id)"
          >
            {{ t("profile.openPlace") }}
          </RouterLink>
        </div>
      </div>
    </article>
  </div>
  <div v-else class="empty-state">
    <p>{{ emptyMessage }}</p>
  </div>
</template>
