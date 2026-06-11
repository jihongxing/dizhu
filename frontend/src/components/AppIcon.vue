<script setup lang="ts">
import { computed } from "vue";

export type IconName =
  | "search"
  | "filter"
  | "locate"
  | "target"
  | "verify"
  | "close"
  | "map"
  | "profile"
  | "eat"
  | "play"
  | "shoot"
  | "rest"
  | "book"
  | "bookmark"
  | "settings"
  | "arrow-left"
  | "share"
  | "chevron-right"
  | "refresh"
  | "globe"
  | "bell"
  | "shield"
  | "bluetooth"
  | "thumb-up"
  | "thumb-down"
  | "plus"
  | "clock"
  | "price"
  | "menu"
  | "flag"
  | "users"
  | "chevron-down";

const props = withDefaults(
  defineProps<{
    name: IconName;
    size?: number;
    stroke?: number;
  }>(),
  {
    size: 20,
    stroke: 1.9
  }
);

const viewBox = "0 0 24 24";

const paths = computed(() => {
  switch (props.name) {
    case "search":
      return [
        { type: "circle", attrs: { cx: "11", cy: "11", r: "6.5" } },
        { type: "line", attrs: { x1: "16", y1: "16", x2: "21", y2: "21" } }
      ];
    case "filter":
      return [
        { type: "line", attrs: { x1: "4", y1: "7", x2: "20", y2: "7" } },
        { type: "line", attrs: { x1: "7", y1: "12", x2: "17", y2: "12" } },
        { type: "line", attrs: { x1: "10", y1: "17", x2: "14", y2: "17" } }
      ];
    case "locate":
      return [
        {
          type: "path",
          attrs: { d: "M12 21s5-4.35 5-9a5 5 0 1 0-10 0c0 4.65 5 9 5 9Z" }
        },
        { type: "circle", attrs: { cx: "12", cy: "12", r: "1.8" } }
      ];
    case "target":
      return [
        { type: "circle", attrs: { cx: "12", cy: "12", r: "6.5" } },
        { type: "circle", attrs: { cx: "12", cy: "12", r: "1.6" } },
        { type: "line", attrs: { x1: "12", y1: "2.5", x2: "12", y2: "5" } },
        { type: "line", attrs: { x1: "12", y1: "19", x2: "12", y2: "21.5" } },
        { type: "line", attrs: { x1: "2.5", y1: "12", x2: "5", y2: "12" } },
        { type: "line", attrs: { x1: "19", y1: "12", x2: "21.5", y2: "12" } }
      ];
    case "verify":
      return [
        {
          type: "path",
          attrs: { d: "M12 21s5-4.35 5-9a5 5 0 1 0-10 0c0 4.65 5 9 5 9Z" }
        },
        { type: "path", attrs: { d: "m10.2 12 1.3 1.3 2.6-2.8" } }
      ];
    case "close":
      return [
        { type: "line", attrs: { x1: "6", y1: "6", x2: "18", y2: "18" } },
        { type: "line", attrs: { x1: "18", y1: "6", x2: "6", y2: "18" } }
      ];
    case "map":
      return [
        {
          type: "path",
          attrs: {
            d: "M9 4.5 3.8 6.7A1 1 0 0 0 3 7.63v10.74a1 1 0 0 0 1.39.92L9 17.5l6 2 5.2-2.2a1 1 0 0 0 .8-.93V5.63a1 1 0 0 0-1.39-.92L15 6.5l-6-2Z"
          }
        },
        { type: "line", attrs: { x1: "9", y1: "4.5", x2: "9", y2: "17.5" } },
        { type: "line", attrs: { x1: "15", y1: "6.5", x2: "15", y2: "19.5" } }
      ];
    case "profile":
      return [
        { type: "circle", attrs: { cx: "12", cy: "8.2", r: "3.2" } },
        {
          type: "path",
          attrs: { d: "M5 19c1.7-3.15 4.1-4.7 7-4.7s5.3 1.55 7 4.7" }
        }
      ];
    case "eat":
      return [
        { type: "line", attrs: { x1: "8", y1: "4.5", x2: "8", y2: "19.5" } },
        { type: "line", attrs: { x1: "5.5", y1: "4.5", x2: "5.5", y2: "10" } },
        {
          type: "line",
          attrs: { x1: "10.5", y1: "4.5", x2: "10.5", y2: "10" }
        },
        { type: "line", attrs: { x1: "5.5", y1: "10", x2: "10.5", y2: "10" } },
        { type: "path", attrs: { d: "M15.5 4.5c1.7 1.5 2 4.3 2 6.6V19.5" } },
        {
          type: "line",
          attrs: { x1: "15.5", y1: "11.2", x2: "18", y2: "11.2" }
        }
      ];
    case "play":
      return [
        {
          type: "path",
          attrs: {
            d: "M7 9.5A3.5 3.5 0 0 1 10.5 6h3A3.5 3.5 0 0 1 17 9.5v5A3.5 3.5 0 0 1 13.5 18h-3A3.5 3.5 0 0 1 7 14.5v-5Z"
          }
        },
        { type: "line", attrs: { x1: "10", y1: "12", x2: "14", y2: "12" } },
        { type: "line", attrs: { x1: "12", y1: "10", x2: "12", y2: "14" } },
        { type: "circle", attrs: { cx: "15.8", cy: "10.3", r: "0.9" } },
        { type: "circle", attrs: { cx: "17.8", cy: "12.3", r: "0.9" } }
      ];
    case "shoot":
      return [
        {
          type: "rect",
          attrs: { x: "4.5", y: "7", width: "15", height: "10", rx: "2.5" }
        },
        { type: "path", attrs: { d: "M9 7l1.2-2h3.6L15 7" } },
        { type: "circle", attrs: { cx: "12", cy: "12", r: "3" } }
      ];
    case "rest":
      return [
        { type: "path", attrs: { d: "M5 13.5h14v3H5Z" } },
        {
          type: "path",
          attrs: {
            d: "M6 13.5v-2.3A2.2 2.2 0 0 1 8.2 9h3.1a2.2 2.2 0 0 1 2.2 2.2v2.3"
          }
        },
        {
          type: "path",
          attrs: {
            d: "M13.5 13.5v-1.6A1.9 1.9 0 0 1 15.4 10H17a2 2 0 0 1 2 2v1.5"
          }
        },
        {
          type: "line",
          attrs: { x1: "6.5", y1: "16.5", x2: "6.5", y2: "19.5" }
        },
        {
          type: "line",
          attrs: { x1: "17.5", y1: "16.5", x2: "17.5", y2: "19.5" }
        }
      ];
    case "book":
      return [
        {
          type: "path",
          attrs: {
            d: "M6 5.5h9.2A2.8 2.8 0 0 1 18 8.3V19H8.4A2.4 2.4 0 0 0 6 21V5.5Z"
          }
        },
        {
          type: "path",
          attrs: {
            d: "M6 5.5h-.4A1.6 1.6 0 0 0 4 7.1v11.8A2.1 2.1 0 0 1 6.1 17H18"
          }
        }
      ];
    case "bookmark":
      return [{ type: "path", attrs: { d: "M7 5.5h10v14l-5-3-5 3v-14Z" } }];
    case "settings":
      return [
        { type: "circle", attrs: { cx: "12", cy: "12", r: "2.6" } },
        {
          type: "path",
          attrs: {
            d: "M19.4 15a1 1 0 0 0 .2 1.1l.1.1a1.8 1.8 0 0 1 0 2.5 1.8 1.8 0 0 1-2.5 0l-.1-.1a1 1 0 0 0-1.1-.2 1 1 0 0 0-.6.9V20a1.8 1.8 0 0 1-3.6 0v-.2a1 1 0 0 0-.7-.9 1 1 0 0 0-1.1.2l-.1.1a1.8 1.8 0 0 1-2.5 0 1.8 1.8 0 0 1 0-2.5l.1-.1a1 1 0 0 0 .2-1.1 1 1 0 0 0-.9-.6H4a1.8 1.8 0 0 1 0-3.6h.2a1 1 0 0 0 .9-.7 1 1 0 0 0-.2-1.1l-.1-.1a1.8 1.8 0 0 1 0-2.5 1.8 1.8 0 0 1 2.5 0l.1.1a1 1 0 0 0 1.1.2 1 1 0 0 0 .6-.9V4a1.8 1.8 0 0 1 3.6 0v.2a1 1 0 0 0 .7.9 1 1 0 0 0 1.1-.2l.1-.1a1.8 1.8 0 0 1 2.5 0 1.8 1.8 0 0 1 0 2.5l-.1.1a1 1 0 0 0-.2 1.1 1 1 0 0 0 .9.6H20a1.8 1.8 0 0 1 0 3.6h-.2a1 1 0 0 0-.9.7 1 1 0 0 0 .2 1.1Z"
          }
        }
      ];
    case "arrow-left":
      return [{ type: "path", attrs: { d: "m15 6-6 6 6 6" } }];
    case "share":
      return [
        { type: "circle", attrs: { cx: "18", cy: "5.5", r: "1.7" } },
        { type: "circle", attrs: { cx: "6", cy: "12", r: "1.7" } },
        { type: "circle", attrs: { cx: "18", cy: "18.5", r: "1.7" } },
        {
          type: "line",
          attrs: { x1: "7.5", y1: "11.1", x2: "16.4", y2: "6.4" }
        },
        {
          type: "line",
          attrs: { x1: "7.5", y1: "12.9", x2: "16.4", y2: "17.6" }
        }
      ];
    case "chevron-right":
      return [{ type: "path", attrs: { d: "m9 6 6 6-6 6" } }];
    case "chevron-down":
      return [{ type: "path", attrs: { d: "m6 9 6 6 6-6" } }];
    case "refresh":
      return [
        { type: "path", attrs: { d: "M20 11a8 8 0 0 0-14.2-4.8" } },
        { type: "path", attrs: { d: "M4 5v4h4" } },
        { type: "path", attrs: { d: "M4 13a8 8 0 0 0 14.2 4.8" } },
        { type: "path", attrs: { d: "M20 19v-4h-4" } }
      ];
    case "globe":
      return [
        { type: "circle", attrs: { cx: "12", cy: "12", r: "8" } },
        { type: "path", attrs: { d: "M4.5 12h15" } },
        { type: "path", attrs: { d: "M12 4a13.5 13.5 0 0 1 0 16" } },
        { type: "path", attrs: { d: "M12 4a13.5 13.5 0 0 0 0 16" } }
      ];
    case "bell":
      return [
        {
          type: "path",
          attrs: {
            d: "M8 18h8m-7-3V11a3 3 0 1 1 6 0v4l1.5 2h-9L9 15Z"
          }
        }
      ];
    case "shield":
      return [
        {
          type: "path",
          attrs: {
            d: "M12 4.5 18 7v4.9c0 3.5-2.1 6.4-6 7.6-3.9-1.2-6-4.1-6-7.6V7l6-2.5Z"
          }
        }
      ];
    case "bluetooth":
      return [
        { type: "path", attrs: { d: "m8 7 8 10-4 3V4l4 3-8 10" } },
        { type: "line", attrs: { x1: "8", y1: "7", x2: "16", y2: "4" } },
        { type: "line", attrs: { x1: "8", y1: "17", x2: "16", y2: "20" } }
      ];
    case "thumb-up":
      return [
        { type: "path", attrs: { d: "M7 10.5v8H4.5v-8H7Z" } },
        {
          type: "path",
          attrs: {
            d: "M7 18.5h8.2a2 2 0 0 0 2-1.6l1-5A2 2 0 0 0 16.3 9.5H13l.6-3.2A1.5 1.5 0 0 0 12.1 4.5h-.4L7 10.5"
          }
        }
      ];
    case "thumb-down":
      return [
        { type: "path", attrs: { d: "M17 13.5v-8h2.5v8H17Z" } },
        {
          type: "path",
          attrs: {
            d: "M17 5.5H8.8a2 2 0 0 0-2 1.6l-1 5A2 2 0 0 0 7.7 14.5H11l-.6 3.2a1.5 1.5 0 0 0 1.5 1.8h.4l4.7-6"
          }
        }
      ];
    case "plus":
      return [
        { type: "line", attrs: { x1: "12", y1: "5", x2: "12", y2: "19" } },
        { type: "line", attrs: { x1: "5", y1: "12", x2: "19", y2: "12" } }
      ];
    case "clock":
      return [
        { type: "circle", attrs: { cx: "12", cy: "12", r: "8" } },
        { type: "path", attrs: { d: "M12 7.5V12l3 2" } }
      ];
    case "price":
      return [
        { type: "path", attrs: { d: "M6 7h8.5a3.5 3.5 0 0 1 0 7H10" } },
        { type: "path", attrs: { d: "M10 4.5v15" } },
        { type: "path", attrs: { d: "M6 12h9" } }
      ];
    case "menu":
      return [
        { type: "path", attrs: { d: "M6 5.5h12v13H6z" } },
        { type: "line", attrs: { x1: "9", y1: "9", x2: "15", y2: "9" } },
        { type: "line", attrs: { x1: "9", y1: "12", x2: "15", y2: "12" } },
        { type: "line", attrs: { x1: "9", y1: "15", x2: "13", y2: "15" } }
      ];
    case "flag":
      return [
        { type: "path", attrs: { d: "M7 20V5.5" } },
        { type: "path", attrs: { d: "M7 6h9l-1.4 3L16 12H7" } }
      ];
    case "users":
      return [
        { type: "circle", attrs: { cx: "9", cy: "8.5", r: "2.8" } },
        {
          type: "path",
          attrs: { d: "M4.5 18c1-2.4 2.5-3.6 4.5-3.6s3.5 1.2 4.5 3.6" }
        },
        { type: "circle", attrs: { cx: "16", cy: "9.5", r: "2.2" } },
        { type: "path", attrs: { d: "M14.8 14.8c1.9.2 3.3 1.2 4.2 3.2" } }
      ];
    default:
      return [];
  }
});
</script>

<template>
  <svg
    class="app-icon"
    :width="size"
    :height="size"
    :viewBox="viewBox"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <template v-for="(segment, index) in paths" :key="`${name}-${index}`">
      <circle
        v-if="segment.type === 'circle'"
        v-bind="segment.attrs"
        :stroke-width="stroke"
        stroke="currentColor"
      />
      <rect
        v-else-if="segment.type === 'rect'"
        v-bind="segment.attrs"
        :stroke-width="stroke"
        stroke="currentColor"
      />
      <line
        v-else-if="segment.type === 'line'"
        v-bind="segment.attrs"
        :stroke-width="stroke"
        stroke="currentColor"
        stroke-linecap="round"
      />
      <path
        v-else
        v-bind="segment.attrs"
        :stroke-width="stroke"
        stroke="currentColor"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </template>
  </svg>
</template>
