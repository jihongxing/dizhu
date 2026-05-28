<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon from "@/components/AppIcon.vue";
import { SUPPORTED_LOCALES, useAppStore } from "@/store/app";
import { useSessionStore } from "@/store/session";
import {
  getProfileSummary,
  updateProfilePreferences
} from "@/features/profile/api";

const { t, locale } = useI18n();
const appStore = useAppStore();
const sessionStore = useSessionStore();

const saving = ref(false);
const error = ref<string | null>(null);
const success = ref<string | null>(null);
const selectedLocale = ref(appStore.locale);

const profile = computed(() => sessionStore.profile);
const localeOptions = computed(() => SUPPORTED_LOCALES);

onMounted(async () => {
  if (profile.value) {
    return;
  }

  try {
    const response = await getProfileSummary();
    sessionStore.setProfile(response);
  } catch {
    // ignore
  }
});

async function savePreferences() {
  saving.value = true;
  error.value = null;
  success.value = null;

  try {
    const response = await updateProfilePreferences({
      preferred_language: selectedLocale.value
    });
    sessionStore.setProfile(response);
    appStore.setLocale(selectedLocale.value);
    locale.value = selectedLocale.value;
    success.value = t("profile.settingsSaved");
  } catch (requestError) {
    error.value =
      requestError instanceof Error ? requestError.message : "settings failed";
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <section class="settings-screen">
    <div class="settings-screen__topbar">
      <RouterLink
        to="/profile"
        class="search-screen__icon"
        :aria-label="t('common.back')"
      >
        <AppIcon name="arrow-left" :size="18" />
      </RouterLink>
      <h2>{{ t("profile.settings") }}</h2>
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
        {{ t("common.manage") }}
      </button>
    </article>

    <article class="settings-promo-card">
      <strong>{{ t("profile.proTitle") }}</strong>
      <p>{{ t("profile.subscriptionModuleCopy") }}</p>
    </article>

    <section class="settings-group">
      <div class="search-section__label">{{ t("common.preferences") }}</div>
      <article class="settings-list-card">
        <label class="settings-list-item settings-list-item--select">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="globe" :size="18" />
              <span>{{ t("common.language") }}</span>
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
            :aria-label="t('common.language')"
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
              <span>{{ t("common.notifications") }}</span>
            </strong>
            <p>{{ t("profile.notificationModuleTitle") }}</p>
          </div>
          <span class="settings-list-item__chevron">
            <AppIcon name="chevron-right" :size="16" />
          </span>
        </div>
      </article>
    </section>

    <section class="settings-group">
      <div class="search-section__label">{{ t("common.privacySecurity") }}</div>
      <article class="settings-list-card">
        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="locate" :size="18" />
              <span>{{ t("common.locationServices") }}</span>
            </strong>
            <p>{{ t("common.whileUsing") }}</p>
          </div>
          <span class="settings-list-item__chevron">
            <AppIcon name="chevron-right" :size="16" />
          </span>
        </div>

        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="bluetooth" :size="18" />
              <span>{{ t("common.proximityVerification") }}</span>
            </strong>
            <p>{{ t("profile.privacyModuleTitle") }}</p>
          </div>
          <button type="button" class="toggle-switch toggle-switch--active">
            <span></span>
          </button>
        </div>

        <div class="settings-list-item">
          <div>
            <strong class="settings-list-item__title">
              <AppIcon name="shield" :size="18" />
              <span>{{ t("common.dataManagement") }}</span>
            </strong>
            <p>{{ t("profile.privacyModuleCopy") }}</p>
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
        {{ saving ? t("common.loading") : t("profile.saveSettings") }}
      </button>
    </div>

    <p v-if="error" class="status-warn">{{ error }}</p>
    <p v-if="success" class="status-ok">{{ success }}</p>
  </section>
</template>
