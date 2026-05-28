import { createI18n } from "vue-i18n";
import { messages } from "@/i18n/messages";

const locale = import.meta.env.VITE_DEFAULT_LOCALE || "zh-CN";

export const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: "en-US",
  messages
});
