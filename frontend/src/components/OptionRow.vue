<script setup lang="ts">
// One answer row: the numbered bubble and the answer. State after grading:
//   idle | right (the right answer, chosen or not) | struck (chosen, wrong) | faded
import Bubble from "./Bubble.vue";
import Rich from "./Rich.vue";
import { computed } from "vue";

const props = defineProps<{ n: number; html: string; state: string; chosen: boolean; locked: boolean }>();
defineEmits<{ choose: [] }>();

const mark = computed(() => {
  if (props.state === "struck") return "struck";
  if (props.chosen) return "filled";
  if (props.state === "right") return "ring";
  return "empty";
});
</script>

<template>
  <li class="row" :class="`is-${state}`">
    <button class="opt" type="button" :disabled="locked" :aria-label="`Answer ${n}`" @click="$emit('choose')">
      <Bubble :label="n" :mark="mark" />
      <Rich class="answer" :html="html" />
      <svg v-if="state === 'right'" class="check" viewBox="0 0 20 20" aria-hidden="true">
        <path d="M4 10.5l4 4L16 6" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="square" />
      </svg>
      <span v-if="state === 'right'" class="sr">Right answer</span>
      <span v-if="state === 'struck'" class="sr">Your answer, wrong</span>
    </button>
  </li>
</template>

<style scoped>
.row { list-style: none; transition: opacity 100ms linear; }
.row:nth-child(even) { background: var(--form-tint); }
.row.is-right { background: var(--form-tint-strong); }
.row.is-faded { opacity: 0.45; }
.opt {
  width: 100%;
  min-height: 60px;
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 8px 16px;
  background: none;
  border: none;
  text-align: left;
  cursor: pointer;
}
.opt:disabled { cursor: default; }
.opt:focus-visible { outline-offset: -2px; }
.opt:not(:disabled):hover :deep(.bubble),
.opt:not(:disabled):focus-visible :deep(.bubble) { box-shadow: inset 0 0 0 2.5px var(--form); }
.answer { font-size: 17px; line-height: 1.35; }
.answer :deep(.katex) { font-size: 22px; }
.check { width: 20px; height: 20px; margin-left: auto; color: var(--form); flex: none; }
.sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
<style scoped>
@media (max-height: 720px) {
  .opt { min-height: 48px; padding: 4px 16px; }
}
</style>
