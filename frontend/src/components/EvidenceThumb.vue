<script setup lang="ts">
import { computed, ref } from "vue";

const props = withDefaults(
  defineProps<{
    src?: string;
    label: string;
    category?: string;
    verified?: boolean;
    size?: "sm" | "md";
  }>(),
  {
    src: "",
    category: "",
    verified: false,
    size: "md"
  }
);

const failed = ref(false);

const showImage = computed(() => Boolean(props.src) && !failed.value);

const initial = computed(() => {
  const trimmed = props.label.trim();
  return trimmed ? Array.from(trimmed)[0] : "食";
});

// Deterministic hue from the label so each dish keeps a stable placeholder color.
const placeholderHue = computed(() => {
  const categoryHue: Record<string, number> = {
    seasonal: 76,
    local_signature: 24,
    long_term_classic: 153,
    festival: 30,
    ingredient: 200
  };
  if (props.category && categoryHue[props.category] !== undefined) {
    return categoryHue[props.category];
  }
  let hash = 0;
  for (const ch of props.label) {
    hash = (hash * 31 + ch.charCodeAt(0)) % 360;
  }
  return hash;
});

const placeholderStyle = computed(() => {
  const h = placeholderHue.value;
  return {
    background: `linear-gradient(135deg, oklch(0.82 0.07 ${h}), oklch(0.7 0.1 ${h}))`,
    color: `oklch(0.28 0.06 ${h})`
  };
});
</script>

<template>
  <div class="lf-thumb" :class="[`lf-thumb--${size}`]">
    <img
      v-if="showImage"
      :src="src"
      :alt="`${label} 实拍`"
      loading="lazy"
      decoding="async"
      @error="failed = true"
    />
    <div
      v-else
      class="lf-thumb__placeholder"
      :style="placeholderStyle"
      aria-hidden="true"
    >
      <span>{{ initial }}</span>
    </div>
    <span v-if="verified && showImage" class="lf-thumb__badge">实拍</span>
  </div>
</template>
