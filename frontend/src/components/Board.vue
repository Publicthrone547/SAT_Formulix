<script setup lang="ts">
// The square of cells. It fills the space it is given and stays square.
// Cells can be dimmed outside one topic, one can be marked as current, and
// a set can be ringed (the ones touched in a session).
import { computed } from "vue";
import { cellClass, cells, side, type Cell } from "../board";

const props = withDefaults(
  defineProps<{ topic?: string; current?: string; ringed?: string[]; interactive?: boolean; wake?: boolean }>(),
  { topic: "", current: "", ringed: () => [], interactive: false, wake: false },
);
const emit = defineEmits<{ hover: [cell: Cell | null]; pick: [cell: Cell] }>();

const n = computed(() => side(cells.value.length));
const ring = computed(() => new Set(props.ringed));
</script>

<template>
  <div class="fit">
    <div
      class="board"
      :class="{ interactive, wake }"
      :style="{ '--n': n }"
      role="img"
      :aria-label="`The board: ${cells.filter((c) => c.level > 0).length} of ${cells.length} formulas lit`"
      @mouseleave="emit('hover', null)"
    >
      <component
        :is="interactive ? 'button' : 'span'"
        v-for="(c, i) in cells"
        :key="c.id"
        class="cell"
        :class="[cellClass(c), { off: topic && c.topic !== topic, cur: c.id === current, ring: ring.has(c.id) }]"
        :style="{ '--i': i }"
        :type="interactive ? 'button' : undefined"
        :tabindex="interactive ? -1 : undefined"
        :aria-label="interactive ? c.title : undefined"
        @mouseenter="emit('hover', c)"
        @click="interactive && emit('pick', c)"
      />
    </div>
  </div>
</template>

<style scoped>
.fit { width: 100%; height: 100%; container-type: size; display: grid; place-items: center; }
.board {
  --size: min(100cqw, 100cqh);
  --gapc: calc(var(--size) / var(--n) * 0.14);
  --glow: calc(var(--size) / var(--n) * 0.45);
  width: var(--size);
  height: var(--size);
  display: grid;
  grid-template-columns: repeat(var(--n), 1fr);
  gap: var(--gapc);
  align-content: start;
}
.cell { border: none; padding: 0; min-width: 0; }
.board.interactive .cell { cursor: pointer; }
.board.interactive .cell:hover { outline: 2px solid var(--text); outline-offset: 1px; }
.cell.off { opacity: 0.22; }
.cell.ring { outline: 1.5px solid var(--text); outline-offset: 1px; }
.cell.cur { background: var(--text); box-shadow: 0 0 0 2px var(--bg), 0 0 0 3.5px var(--text); animation: pulse 1.8s ease-in-out infinite; }
@keyframes pulse { 50% { opacity: 0.55; } }

/* Once per launch the board wakes up: the cells come on in a quick sweep. */
.board.wake .cell { animation: wake 380ms var(--ease) backwards; animation-delay: calc(var(--i) * 3ms); }
@keyframes wake { from { opacity: 0; transform: scale(0.6); } }
</style>
