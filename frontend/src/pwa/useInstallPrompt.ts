import { onBeforeUnmount, onMounted, ref } from "vue";

// The beforeinstallprompt event is not yet in the standard lib DOM types.
type BeforeInstallPromptEvent = Event & {
  readonly platforms: string[];
  readonly userChoice: Promise<{
    outcome: "accepted" | "dismissed";
    platform: string;
  }>;
  prompt: () => Promise<void>;
};

const DISMISS_KEY = "lf_pwa_install_dismissed";
// After a dismissal we stay quiet for this long before offering again.
const DISMISS_TTL_MS = 14 * 24 * 60 * 60 * 1000; // 14 days

function isStandalone(): boolean {
  if (window.matchMedia?.("(display-mode: standalone)").matches) {
    return true;
  }
  // iOS Safari exposes navigator.standalone instead of display-mode.
  return (
    (navigator as Navigator & { standalone?: boolean }).standalone === true
  );
}

function isIos(): boolean {
  const ua = navigator.userAgent;
  const iosDevice = /iphone|ipad|ipod/i.test(ua);
  // iPadOS 13+ reports as Mac; detect via touch points.
  const iPadOs = /macintosh/i.test(ua) && (navigator.maxTouchPoints ?? 0) > 1;
  return iosDevice || iPadOs;
}

function dismissedRecently(): boolean {
  try {
    const raw = localStorage.getItem(DISMISS_KEY);
    if (!raw) {
      return false;
    }
    const at = Number(raw);
    if (!Number.isFinite(at)) {
      return false;
    }
    return Date.now() - at < DISMISS_TTL_MS;
  } catch {
    return false;
  }
}

export function useInstallPrompt() {
  const canPrompt = ref(false);
  const showBanner = ref(false);
  const isIosGuide = ref(false);
  const installed = ref(false);

  let deferred: BeforeInstallPromptEvent | null = null;

  function evaluate() {
    if (installed.value || isStandalone()) {
      installed.value = true;
      showBanner.value = false;
      return;
    }
    if (dismissedRecently()) {
      showBanner.value = false;
      return;
    }
    // Native prompt path (Chrome / Edge / Android).
    if (canPrompt.value) {
      isIosGuide.value = false;
      showBanner.value = true;
      return;
    }
    // iOS Safari never fires beforeinstallprompt; offer manual guidance.
    if (isIos()) {
      isIosGuide.value = true;
      showBanner.value = true;
    }
  }

  function onBeforeInstallPrompt(event: Event) {
    event.preventDefault();
    deferred = event as BeforeInstallPromptEvent;
    canPrompt.value = true;
    evaluate();
  }

  function onAppInstalled() {
    installed.value = true;
    showBanner.value = false;
    deferred = null;
    canPrompt.value = false;
  }

  async function promptInstall() {
    if (!deferred) {
      return;
    }
    await deferred.prompt();
    const choice = await deferred.userChoice;
    deferred = null;
    canPrompt.value = false;
    showBanner.value = false;
    if (choice.outcome === "dismissed") {
      rememberDismissal();
    }
  }

  function rememberDismissal() {
    try {
      localStorage.setItem(DISMISS_KEY, String(Date.now()));
    } catch {
      // ignore storage failures
    }
  }

  function dismiss() {
    showBanner.value = false;
    rememberDismissal();
  }

  onMounted(() => {
    window.addEventListener("beforeinstallprompt", onBeforeInstallPrompt);
    window.addEventListener("appinstalled", onAppInstalled);
    // iOS has no event to wait on, so evaluate once after mount.
    evaluate();
  });

  onBeforeUnmount(() => {
    window.removeEventListener("beforeinstallprompt", onBeforeInstallPrompt);
    window.removeEventListener("appinstalled", onAppInstalled);
  });

  return {
    showBanner,
    isIosGuide,
    installed,
    promptInstall,
    dismiss
  };
}
