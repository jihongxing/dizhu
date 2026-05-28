import { defineStore } from "pinia";

export const SUPPORTED_LOCALES = [
  { value: "zh-CN", label: "简体中文" },
  { value: "en-US", label: "English" },
  { value: "ja-JP", label: "日本語" },
  { value: "ko-KR", label: "한국어" }
] as const;

type LocaleValue = (typeof SUPPORTED_LOCALES)[number]["value"];

const storageKey = "dianzhu.locale";

function resolveInitialLocale(): LocaleValue {
  const fallback = (import.meta.env.VITE_DEFAULT_LOCALE ||
    "zh-CN") as LocaleValue;

  if (typeof window === "undefined") {
    return fallback;
  }

  const cached = window.localStorage.getItem(storageKey) as LocaleValue | null;

  if (cached && SUPPORTED_LOCALES.some((item) => item.value === cached)) {
    return cached;
  }

  return fallback;
}

export const useAppStore = defineStore("app", {
  state: () => ({
    locale: resolveInitialLocale()
  }),
  actions: {
    setLocale(locale: LocaleValue) {
      this.locale = locale;
      if (typeof window !== "undefined") {
        window.localStorage.setItem(storageKey, locale);
      }
    }
  }
});
