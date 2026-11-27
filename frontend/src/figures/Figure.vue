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
.fig { width: 200px; height: 150px; overflow: visible; flex: none; }
path { fill: none; stroke: var(--graphite); stroke-width: 1.5; stroke-linejoin: round; stroke-linecap: round; }
path.dash { stroke-dasharray: 4 4; stroke-linecap: butt; }
path.ask { stroke: var(--form); stroke-width: 2.5; }
path.ask.dash { stroke-dasharray: none; }
text { fill: var(--graphite); }
.math { font-family: KaTeX_Math, serif; font-style: italic; font-size: 16px; }
.main { font-family: KaTeX_Main, serif; font-size: 13px; }
.word { font-family: var(--sans); font-size: 11px; font-stretch: 85%; fill: var(--graphite-soft); }
text.ask { fill: var(--form); font-family: var(--sans); font-weight: 700; font-size: 15px; }
</style>
