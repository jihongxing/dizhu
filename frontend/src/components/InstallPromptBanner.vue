<script setup lang="ts">
import AppIcon from "@/components/AppIcon.vue";
import { useInstallPrompt } from "@/pwa/useInstallPrompt";

const { showBanner, isIosGuide, promptInstall, dismiss } = useInstallPrompt();
</script>

<template>
  <Transition name="lf-install-fade">
    <div
      v-if="showBanner"
      class="lf-install-banner"
      role="dialog"
      aria-label="安装到主屏幕"
    >
      <span class="lf-install-banner__icon">
        <AppIcon name="plus" :size="20" />
      </span>

      <div class="lf-install-banner__text">
        <strong>把「店主」装到主屏幕</strong>
        <p v-if="isIosGuide">
          点击底部分享按钮，选择「添加到主屏幕」即可像 App 一样打开。
        </p>
        <p v-else>装好后离线也能查在地清单，启动更快。</p>
      </div>

      <div class="lf-install-banner__actions">
        <button
          v-if="!isIosGuide"
          class="lf-install-banner__cta"
          type="button"
          @click="promptInstall"
        >
          安装
        </button>
        <button
          class="lf-install-banner__close"
          type="button"
          aria-label="暂不安装"
          @click="dismiss"
        >
          <AppIcon name="close" :size="16" />
        </button>
      </div>
    </div>
  </Transition>
</template>
