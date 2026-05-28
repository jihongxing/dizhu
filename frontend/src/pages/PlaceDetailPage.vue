<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { useI18n } from "vue-i18n";
import AppIcon from "@/components/AppIcon.vue";
import QRCode from "qrcode";
import {
  challengeLord,
  createTag,
  getConsensusSummary,
  getPlaceDetail,
  getSavedPlaceState,
  objectTag,
  postArrivalCheck,
  savePlace,
  supportTag,
  unsavePlace
} from "@/features/place/api";
import type {
  ConsensusSummaryResponse,
  PlaceDetailResponse
} from "@/entities/place/types";
import { useSessionStore } from "@/store/session";

const props = defineProps<{
  placeId: string;
}>();

const { t } = useI18n();
const sessionStore = useSessionStore();

const detail = ref<PlaceDetailResponse | null>(null);
const summary = ref<ConsensusSummaryResponse | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);
const summaryError = ref<string | null>(null);
const actionMessage = ref<string | null>(null);
const arrivalLoading = ref(false);
const tagLoading = ref<number | "create" | null>(null);
const challengeLoading = ref(false);
const objectingTagId = ref<number | null>(null);
const tagComposerOpen = ref(false);
const shareOpen = ref(false);
const shareLoading = ref(false);
const shareMessage = ref<string | null>(null);
const shareError = ref<string | null>(null);
const shareQrDataUrl = ref<string | null>(null);
const savingQr = ref(false);
const savedPlace = ref(false);
const saveLoading = ref(false);

const arrivalForm = reactive({
  lat: 31.2301,
  lng: 121.4584,
  accuracy: 18.5,
  device_fingerprint: "web-demo-device"
});

const createTagForm = reactive({
  dimension: "scene",
  tag_name: ""
});

const objectForm = reactive({
  reason_code: "OUTDATED",
  note: ""
});

const arrivalContext = computed(() =>
  sessionStore.getArrivalContext(props.placeId)
);

const heroImage = computed(
  () =>
    detail.value?.images[0]?.url ||
    "https://images.unsplash.com/photo-1495474472287-4d71bcdd2085?auto=format&fit=crop&w=1200&q=80"
);

const currentGuideText = computed(
  () =>
    summary.value?.current_guide_text ||
    detail.value?.current_guide?.guide_text ||
    t("place.latestGuideFallback")
);

const currentLordName = computed(
  () =>
    summary.value?.current_lord_nickname ||
    detail.value?.current_lord?.nickname ||
    t("place.latestLordFallback")
);

const topTags = computed(
  () => summary.value?.top_tags || detail.value?.tags || []
);

const shareUrl = computed(() => {
  if (typeof window === "undefined") {
    return `/places/${props.placeId}`;
  }
  return new URL(`/places/${props.placeId}`, window.location.origin).toString();
});

const shareTitle = computed(() =>
  detail.value ? `${detail.value.place_name} · DianZhu` : "DianZhu"
);

const shareText = computed(() =>
  detail.value
    ? `${detail.value.place_name} · ${currentGuideText.value}`
    : currentGuideText.value
);

const isWeChatBrowser = computed(() => {
  if (typeof navigator === "undefined") {
    return false;
  }
  return /MicroMessenger/i.test(navigator.userAgent);
});

const sharePlaceName = computed(() => detail.value?.place_name || "DianZhu");

const actionTags = computed(() => topTags.value.slice(0, 4));

const primaryTag = computed(() => actionTags.value[0] ?? null);

const canUseConsensusActions = computed(
  () => arrivalContext.value?.arrival_type === "ONSITE"
);

const categoryLabel = computed(() => {
  if (!detail.value) {
    return "";
  }
  return [detail.value.category, detail.value.subcategory]
    .filter(Boolean)
    .join(" / ");
});

const presenceCount = computed(() => detail.value?.current_presence ?? 0);

const signatureItems = computed(() =>
  detail.value?.signature_items?.length
    ? detail.value.signature_items
    : (detail.value?.best_for ?? [])
);

const menuItems = computed(() => detail.value?.menu_items ?? []);

const facilities = computed(() => detail.value?.facilities ?? []);

const businessFacts = computed(() => {
  if (!detail.value) {
    return [];
  }
  return [
    {
      icon: "clock" as const,
      label: t("place.openingHours"),
      value: detail.value.opening_hours || t("common.unknown")
    },
    {
      icon: "price" as const,
      label: t("place.averageSpend"),
      value: detail.value.average_spend || t("common.unknown")
    },
    {
      icon: "menu" as const,
      label: t("place.businessContent"),
      value: detail.value.business_content || detail.value.list_note
    }
  ].filter((item) => item.value);
});

const dimensionOptions = computed(() => [
  { value: "scene", label: t("place.dimensionScene") },
  { value: "mood", label: t("place.dimensionMood") },
  { value: "time", label: t("place.dimensionTime") },
  { value: "crowd", label: t("place.dimensionCrowd") }
]);

function setMessage(message: string | null) {
  actionMessage.value = message;
}

async function ensureShareQrCode() {
  if (shareQrDataUrl.value) {
    return;
  }

  shareQrDataUrl.value = await QRCode.toDataURL(shareUrl.value, {
    width: 320,
    margin: 1,
    color: {
      dark: "#111315",
      light: "#F2EFE8"
    }
  });
}

async function openShareSheet() {
  shareOpen.value = true;
  shareError.value = null;
  shareMessage.value = null;

  try {
    await ensureShareQrCode();
  } catch (error) {
    shareError.value =
      error instanceof Error ? error.message : t("place.shareQrGenerateFailed");
  }
}

async function shareBySystem() {
  if (
    typeof navigator === "undefined" ||
    typeof navigator.share !== "function"
  ) {
    shareError.value = t("place.shareUnsupported");
    return;
  }

  shareLoading.value = true;
  shareError.value = null;
  shareMessage.value = null;

  try {
    await navigator.share({
      title: shareTitle.value,
      text: shareText.value,
      url: shareUrl.value
    });
    shareMessage.value = t("place.shareSuccess");
  } catch (error) {
    if (error instanceof Error && error.name === "AbortError") {
      shareMessage.value = null;
    } else {
      shareError.value =
        error instanceof Error ? error.message : t("place.shareFailed");
    }
  } finally {
    shareLoading.value = false;
  }
}

async function copyShareLink() {
  shareError.value = null;
  shareMessage.value = null;

  try {
    if (
      typeof navigator !== "undefined" &&
      navigator.clipboard &&
      typeof navigator.clipboard.writeText === "function"
    ) {
      await navigator.clipboard.writeText(shareUrl.value);
    } else if (typeof window !== "undefined") {
      const input = document.createElement("input");
      input.value = shareUrl.value;
      document.body.appendChild(input);
      input.select();
      document.execCommand("copy");
      document.body.removeChild(input);
    }
    shareMessage.value = t("place.shareCopySuccess");
  } catch (error) {
    shareError.value =
      error instanceof Error ? error.message : t("place.shareCopyFailed");
  }
}

async function saveShareQrCode() {
  if (!shareQrDataUrl.value) {
    await ensureShareQrCode();
  }

  if (!shareQrDataUrl.value) {
    shareError.value = t("place.shareQrUnavailable");
    return;
  }

  savingQr.value = true;
  shareError.value = null;
  shareMessage.value = null;

  try {
    const link = document.createElement("a");
    link.href = shareQrDataUrl.value;
    link.download = `${detail.value?.place_name || "dianzhu-place"}-qr.png`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    shareMessage.value = t("place.shareQrSuccess");
  } catch (error) {
    shareError.value =
      error instanceof Error ? error.message : t("place.shareQrSaveFailed");
  } finally {
    savingQr.value = false;
  }
}

function buildArrivalPayload() {
  return {
    lat: Number(arrivalForm.lat),
    lng: Number(arrivalForm.lng),
    accuracy: Number(arrivalForm.accuracy),
    device_fingerprint: arrivalForm.device_fingerprint,
    timestamp: new Date().toISOString()
  };
}

async function loadData() {
  loading.value = true;
  error.value = null;
  summaryError.value = null;

  try {
    const [detailResponse, summaryResponse, savedResponse] = await Promise.all([
      getPlaceDetail(props.placeId),
      getConsensusSummary(props.placeId),
      getSavedPlaceState(props.placeId).catch(() => null)
    ]);

    detail.value = detailResponse;
    summary.value = summaryResponse;
    if (savedResponse) {
      savedPlace.value = savedResponse.saved;
    }
    sessionStore.setConsensusSummary(props.placeId, summaryResponse);
  } catch (requestError) {
    error.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.detailLoadFailed");
  } finally {
    loading.value = false;
  }
}

async function refreshSummary() {
  try {
    const response = await getConsensusSummary(props.placeId);
    summary.value = response;
    sessionStore.setConsensusSummary(props.placeId, response);
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.summaryLoadFailed");
  }
}

async function verifyArrival() {
  arrivalLoading.value = true;
  setMessage(null);

  try {
    const response = await postArrivalCheck(
      props.placeId,
      buildArrivalPayload()
    );
    sessionStore.setArrivalContext(props.placeId, response);
    setMessage(t("place.arrivalSuccess"));
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.arrivalCheckFailed");
  } finally {
    arrivalLoading.value = false;
  }
}

async function toggleSavedPlace() {
  saveLoading.value = true;
  setMessage(null);
  summaryError.value = null;

  try {
    const response = savedPlace.value
      ? await unsavePlace(props.placeId)
      : await savePlace(props.placeId);
    savedPlace.value = response.saved;
    setMessage(
      response.saved ? t("place.saveSuccess") : t("place.unsaveSuccess")
    );
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.saveFailed");
  } finally {
    saveLoading.value = false;
  }
}

function requireArrivalToken() {
  const token = arrivalContext.value?.arrival_token;
  if (!token) {
    summaryError.value = t("place.actionBlocked");
    return null;
  }
  return token;
}

async function runSupport(tagId: number) {
  const token = requireArrivalToken();
  if (!token) {
    return;
  }

  tagLoading.value = tagId;
  setMessage(null);

  try {
    await supportTag(props.placeId, tagId, {
      arrival_token: token,
      source: "detail_page"
    });
    await refreshSummary();
    setMessage(t("place.tagSupported"));
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.supportFailed");
  } finally {
    tagLoading.value = null;
  }
}

async function runObject(tagId: number) {
  const token = requireArrivalToken();
  if (!token) {
    return;
  }

  tagLoading.value = tagId;
  setMessage(null);

  try {
    await objectTag(props.placeId, tagId, {
      arrival_token: token,
      reason_code: objectForm.reason_code,
      note: objectForm.note.trim() || undefined
    });
    objectForm.note = "";
    objectingTagId.value = null;
    await refreshSummary();
    setMessage(t("place.tagObjected"));
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.objectFailed");
  } finally {
    tagLoading.value = null;
  }
}

async function submitTag() {
  const token = requireArrivalToken();
  if (!token || !createTagForm.tag_name.trim()) {
    return;
  }

  tagLoading.value = "create";
  setMessage(null);

  try {
    await createTag(props.placeId, {
      dimension: createTagForm.dimension,
      tag_name: createTagForm.tag_name.trim(),
      arrival_token: token
    });
    createTagForm.tag_name = "";
    tagComposerOpen.value = false;
    await loadData();
    setMessage(t("place.tagCreated"));
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.tagCreateFailed");
  } finally {
    tagLoading.value = null;
  }
}

async function runChallenge() {
  const token = requireArrivalToken();
  if (!token) {
    return;
  }

  challengeLoading.value = true;
  setMessage(null);

  try {
    const response = await challengeLord(props.placeId, {
      arrival_token: token
    });
    await loadData();
    setMessage(
      response.replaced
        ? t("place.challengeSucceeded")
        : t("place.challengeRecorded")
    );
  } catch (requestError) {
    summaryError.value =
      requestError instanceof Error
        ? requestError.message
        : t("place.challengeFailed");
  } finally {
    challengeLoading.value = false;
  }
}

onMounted(() => {
  void loadData();
});

watch(
  () => props.placeId,
  (_, previousPlaceId) => {
    objectingTagId.value = null;
    tagComposerOpen.value = false;
    if (previousPlaceId) {
      sessionStore.clearArrivalContext(previousPlaceId);
    }
    void loadData();
  }
);
</script>

<template>
  <section class="place-screen">
    <article v-if="loading" class="panel">
      <p>{{ t("common.loading") }}</p>
    </article>

    <article v-else-if="error" class="panel">
      <p class="status-warn">{{ error }}</p>
    </article>

    <template v-else-if="detail">
      <section class="place-hero">
        <img
          :src="heroImage"
          :alt="detail.place_name"
          class="place-hero__image"
        />
        <div class="place-hero__overlay">
          <div class="place-hero__actions">
            <RouterLink
              to="/"
              class="place-hero__icon"
              :aria-label="t('common.back')"
            >
              <AppIcon name="arrow-left" :size="18" />
            </RouterLink>
            <button
              type="button"
              class="place-hero__icon"
              :aria-label="t('common.share')"
              @click="openShareSheet"
            >
              <AppIcon name="share" :size="18" />
            </button>
          </div>

          <div class="place-hero__body">
            <div class="place-hero__title-row">
              <div>
                <h2>{{ detail.place_name }}</h2>
                <span class="place-hero__badge">{{ categoryLabel }}</span>
              </div>
              <div class="place-weight-card">
                <span>{{ t("place.weightLabel") }}</span>
                <strong>{{ summary?.current_lord?.lord_score || 92 }}</strong>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section class="place-sheet">
        <div class="place-address-row">
          <AppIcon name="locate" :size="18" />
          <span>{{ detail.address_text }}</span>
        </div>

        <section class="place-presence-card">
          <div class="place-presence-card__main">
            <span class="place-presence-card__dot"></span>
            <div>
              <strong>{{ t("place.verifiedPresence") }}</strong>
              <p>{{ t("place.realTimeOccupancy") }}</p>
            </div>
          </div>
          <strong class="place-presence-card__count">
            {{ presenceCount }} {{ t("place.peopleUnit") }}
          </strong>
        </section>

        <section class="place-info-grid">
          <article v-for="item in businessFacts" :key="item.label">
            <span class="place-info-grid__icon">
              <AppIcon :name="item.icon" :size="18" />
            </span>
            <small>{{ item.label }}</small>
            <strong>{{ item.value }}</strong>
          </article>
        </section>

        <section class="place-section place-section--light">
          <p class="place-section__label">{{ t("place.signatureTitle") }}</p>
          <div class="place-signature-list">
            <span v-for="item in signatureItems" :key="item">
              {{ item }}
            </span>
          </div>
        </section>

        <section class="place-section place-section--light">
          <p class="place-section__label">{{ t("place.menuTitle") }}</p>
          <div class="place-menu-list">
            <article v-for="item in menuItems" :key="item.name">
              <div>
                <strong>{{ item.name }}</strong>
                <p v-if="item.note">{{ item.note }}</p>
              </div>
              <span>{{ item.price }}</span>
            </article>
          </div>
        </section>

        <section class="place-section place-section--light">
          <div class="place-section__head">
            <div>
              <p class="place-section__label">{{ t("place.topTags") }}</p>
              <h3>{{ t("place.realConsensusTags") }}</h3>
            </div>
          </div>

          <div class="place-tag-grid">
            <button
              v-for="tag in actionTags"
              :key="tag.tag_id"
              type="button"
              class="place-tag-chip"
              :disabled="!canUseConsensusActions || tagLoading === tag.tag_id"
              @click="runSupport(tag.tag_id)"
            >
              {{ tag.tag_name }}
            </button>
          </div>

          <div class="place-action-row place-action-row--fixed">
            <button
              type="button"
              class="place-pill-button"
              :disabled="!canUseConsensusActions || !primaryTag"
              @click="primaryTag && runSupport(primaryTag.tag_id)"
            >
              <AppIcon name="thumb-up" :size="18" />
              <span>{{ t("place.tagSupport") }}</span>
            </button>
            <button
              type="button"
              class="place-pill-button"
              :disabled="!canUseConsensusActions || !primaryTag"
              @click="objectingTagId = primaryTag?.tag_id || null"
            >
              <AppIcon name="thumb-down" :size="18" />
              <span>{{ t("place.tagObject") }}</span>
            </button>
            <button
              type="button"
              class="place-pill-button place-pill-button--primary"
              :disabled="!canUseConsensusActions"
              @click="tagComposerOpen = true"
            >
              <AppIcon name="plus" :size="18" />
              <span>{{ t("place.tagCreateTitle") }}</span>
            </button>
          </div>

          <p v-if="!canUseConsensusActions" class="place-lock-hint">
            {{ t("place.actionBlocked") }}
          </p>

          <div v-if="objectingTagId" class="objection-box">
            <div class="form-grid">
              <label class="field">
                <span>{{ t("place.objectReason") }}</span>
                <select v-model="objectForm.reason_code">
                  <option value="OUTDATED">OUTDATED</option>
                  <option value="NOT_TRUE">NOT_TRUE</option>
                  <option value="TOO_GENERIC">TOO_GENERIC</option>
                </select>
              </label>
              <label class="field field--wide">
                <span>{{ t("place.objectNote") }}</span>
                <input
                  v-model="objectForm.note"
                  type="text"
                  :placeholder="t('place.objectNotePlaceholder')"
                />
              </label>
            </div>
            <button
              type="button"
              class="button button--primary-emerald"
              :disabled="tagLoading === objectingTagId"
              @click="runObject(objectingTagId)"
            >
              {{ t("place.objectSubmit") }}
            </button>
          </div>

          <div v-if="tagComposerOpen" class="objection-box">
            <div class="form-grid">
              <label class="field">
                <span>{{ t("place.tagDimension") }}</span>
                <select v-model="createTagForm.dimension">
                  <option
                    v-for="option in dimensionOptions"
                    :key="option.value"
                    :value="option.value"
                  >
                    {{ option.label }}
                  </option>
                </select>
              </label>
              <label class="field field--wide">
                <span>{{ t("place.tagName") }}</span>
                <input
                  v-model="createTagForm.tag_name"
                  type="text"
                  :placeholder="t('place.tagNamePlaceholder')"
                />
              </label>
            </div>
            <button
              type="button"
              class="button button--primary-emerald"
              :disabled="tagLoading === 'create'"
              @click="submitTag"
            >
              {{ t("place.tagCreateSubmit") }}
            </button>
          </div>
        </section>

        <section class="place-owner-card">
          <p class="place-section__label">{{ t("place.currentLord") }}</p>
          <div class="place-owner-card__row">
            <div class="place-owner-card__avatar">
              {{ currentLordName.slice(0, 1) }}
            </div>
            <div>
              <strong>{{ currentLordName }}</strong>
              <p>“{{ currentGuideText }}”</p>
            </div>
          </div>
          <button
            type="button"
            class="place-owner-card__challenge"
            :disabled="!canUseConsensusActions || challengeLoading"
            @click="runChallenge"
          >
            <AppIcon name="flag" :size="18" />
            <span>
              {{
                challengeLoading
                  ? t("place.challengePending")
                  : t("place.challengeLord")
              }}
            </span>
          </button>
        </section>

        <section class="place-section place-section--light">
          <p class="place-section__label">{{ t("place.decisionInfoTitle") }}</p>
          <div class="place-decision-list">
            <div>
              <strong>{{ t("place.bestForTitle") }}</strong>
              <p>{{ detail.best_for.join(" / ") }}</p>
            </div>
            <div>
              <strong>{{ t("place.facilitiesTitle") }}</strong>
              <p>{{ facilities.join(" / ") || t("common.unknown") }}</p>
            </div>
            <div>
              <strong>{{ t("place.arrivalDistance") }}</strong>
              <p>
                {{
                  arrivalContext
                    ? `${Math.round(arrivalContext.distance_meters)}m`
                    : `${detail.distance_km.toFixed(1)}km`
                }}
              </p>
            </div>
          </div>
        </section>

        <section
          v-if="summaryError || actionMessage"
          class="place-section place-section--light"
        >
          <p v-if="summaryError" class="status-warn feedback-text">
            {{ summaryError }}
          </p>
          <p v-if="actionMessage" class="status-ok feedback-text">
            {{ actionMessage }}
          </p>
        </section>
      </section>

      <div class="place-bottom-bar">
        <button
          type="button"
          class="place-bottom-bar__save"
          :class="{ 'place-bottom-bar__save--active': savedPlace }"
          :disabled="saveLoading"
          :aria-label="
            savedPlace ? t('place.unsavePlace') : t('place.savePlace')
          "
          @click="toggleSavedPlace"
        >
          <AppIcon name="bookmark" :size="26" />
        </button>
        <button
          type="button"
          class="place-bottom-bar__verify"
          :disabled="arrivalLoading"
          @click="verifyArrival"
        >
          <AppIcon name="verify" :size="22" />
          <span>{{
            arrivalLoading ? t("place.verifying") : t("place.verifyPresence")
          }}</span>
        </button>
      </div>
    </template>

    <div v-if="shareOpen" class="overlay-shell" @click.self="shareOpen = false">
      <section class="overlay-card overlay-card--sheet share-sheet">
        <div class="overlay-grab"></div>
        <div class="overlay-head">
          <div>
            <p class="eyebrow">{{ t("place.shareEyebrow") }}</p>
            <h3>{{ sharePlaceName }}</h3>
          </div>
          <button
            type="button"
            class="overlay-close"
            :aria-label="t('common.close')"
            @click="shareOpen = false"
          >
            <AppIcon name="close" :size="18" />
          </button>
        </div>

        <div class="share-sheet__hero">
          <div class="share-sheet__copy">
            <strong>{{ currentGuideText }}</strong>
            <p>{{ shareUrl }}</p>
          </div>
        </div>

        <div v-if="isWeChatBrowser" class="share-sheet__wechat-tip">
          <div class="share-sheet__wechat-icon">
            <AppIcon name="share" :size="18" />
          </div>
          <div>
            <strong>{{ t("place.shareWechatTitle") }}</strong>
            <p>{{ t("place.shareWechatHint") }}</p>
          </div>
        </div>

        <div class="share-sheet__actions">
          <button
            type="button"
            class="button button--primary-emerald"
            :disabled="shareLoading"
            @click="shareBySystem"
          >
            {{
              shareLoading
                ? t("place.shareSystemLoading")
                : t("place.shareSystem")
            }}
          </button>
          <button
            type="button"
            class="button button--ghost"
            @click="copyShareLink"
          >
            {{ t("place.shareCopyLink") }}
          </button>
        </div>

        <div class="overlay-group">
          <strong>{{ t("place.shareQrTitle") }}</strong>
          <p>{{ t("place.shareQrHint") }}</p>
          <div class="share-sheet__qr-wrap">
            <img
              v-if="shareQrDataUrl"
              :src="shareQrDataUrl"
              :alt="detail?.place_name || 'QR code'"
              class="share-sheet__qr"
            />
          </div>
          <button
            type="button"
            class="button button--ghost"
            :disabled="savingQr"
            @click="saveShareQrCode"
          >
            {{
              savingQr ? t("place.shareSaveQrLoading") : t("place.shareSaveQr")
            }}
          </button>
        </div>

        <p
          v-if="shareError"
          class="status-warn feedback-text feedback-text--lg"
        >
          {{ shareError }}
        </p>
        <p
          v-if="shareMessage"
          class="status-ok feedback-text feedback-text--lg"
        >
          {{ shareMessage }}
        </p>
      </section>
    </div>
  </section>
</template>
