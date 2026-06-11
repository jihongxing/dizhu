<script setup lang="ts">
import { RouterLink } from "vue-router";
</script>

<template>
  <section class="lf-page">
    <section class="lf-empty">
      <strong>这个页面不存在</strong>
      <p>链接可能已经失效，或者地址输入有误。</p>
      <RouterLink class="lf-primary-button" to="/">回到在地首页</RouterLink>
    </section>
  </section>
</template>
