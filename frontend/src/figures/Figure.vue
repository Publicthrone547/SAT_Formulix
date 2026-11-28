<script setup lang="ts">
// Draws the figure for a card as inline SVG: graphite strokes, dashed
// heights and hidden edges, and the asked-about quantity in form green.
import { computed } from "vue";
import { figures } from "./index";

const props = defineProps<{ id: string }>();
const shapes = computed(() => figures[props.id]?.() ?? []);
</script>

<template>
  <svg v-if="shapes.length" class="fig" viewBox="0 0 200 150" role="img" :aria-label="`Figure: ${id.replace(/-/g, ' ')}`">
    <template v-for="(s, i) in shapes" :key="i">
      <path v-if="s.k === 'path'" :d="s.d" :class="{ dash: s.dash, ask: s.ask }" />
      <text
        v-else
        :x="s.at.x"
        :y="s.at.y"
        :class="[s.font, { ask: s.ask }]"
        :text-anchor="s.anchor ?? 'middle'"
        :transform="s.rotate ? `rotate(${s.rotate} ${s.at.x} ${s.at.y})` : undefined"
      >{{ s.text }}</text>
    </template>
  </svg>
</template>

<style scoped>
.fig { width: clamp(180px, 17vw, 260px); height: auto; aspect-ratio: 4 / 3; overflow: visible; flex: none; }
path { fill: none; stroke: var(--text); stroke-width: 1.4; stroke-linejoin: round; stroke-linecap: round; opacity: 0.9; }
path.dash { stroke-dasharray: 4 4; stroke-linecap: butt; opacity: 0.6; }
path.ask { stroke: var(--amber); stroke-width: 2.5; opacity: 1; }
path.ask.dash { stroke-dasharray: none; }
text { fill: var(--text); }
.math { font-family: KaTeX_Math, serif; font-style: italic; font-size: 16px; }
.main { font-family: KaTeX_Main, serif; font-size: 13px; }
.word { font-family: var(--sans); font-size: 11px; font-stretch: 85%; fill: var(--text-2); }
text.ask { fill: var(--amber); font-family: var(--sans); font-weight: 700; font-size: 15px; }
</style>
