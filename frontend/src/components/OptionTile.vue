<script setup lang="ts">
// One answer: its key and the formula. After grading:
//   idle | right (the right answer, chosen or not) | struck (chosen, wrong) | faded
import Rich from "./Rich.vue";

defineProps<{ n: number; html: string; state: string; locked: boolean }>();
defineEmits<{ choose: [] }>();
</script>

<template>
  <li class="tile" :class="`is-${state}`">
    <button class="opt" type="button" :disabled="locked" :aria-label="`Answer ${n}`" @click="$emit('choose')">
      <span class="key">
        <svg v-if="state === 'right'" viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 10.5l3.5 3.5 7.5-8" /></svg>
        <svg v-else-if="state === 'struck'" viewBox="0 0 20 20" aria-hidden="true"><path d="M5.5 5.5l9 9m0-9l-9 9" /></svg>
        <template v-else>{{ n }}</template>
      </span>
      <Rich class="answer" :html="html" />
      <span v-if="state === 'right'" class="sr">Right answer</span>
      <span v-if="state === 'struck'" class="sr">Your answer, wrong</span>
    </button>
  </li>
</template>

<style scoped>
.tile { transition: opacity 160ms var(--ease); }
.opt {
  width: 100%;
  height: 100%;
  min-height: clamp(64px, 10vh, 124px);
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 18px;
  border: none;
  border-radius: 14px;
  background: var(--panel);
  box-shadow: inset 0 0 0 1.5px var(--line);
  text-align: left;
  cursor: pointer;
  transition: background-color 140ms var(--ease), box-shadow 140ms var(--ease), transform 140ms var(--ease);
}
.opt:disabled { cursor: default; }
.opt:not(:disabled):hover { background: var(--panel-2); box-shadow: inset 0 0 0 1.5px var(--line-2); }
.opt:not(:disabled):active { transform: scale(0.99); }
.key {
  width: 30px;
  height: 30px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: 8px;
  background: var(--panel-2);
  box-shadow: inset 0 0 0 1px var(--line-2), inset 0 -2px 0 var(--line-2);
  color: var(--text-2);
  font-size: 14px;
  font-weight: 700;
}
.key svg { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 2.6; stroke-linecap: round; stroke-linejoin: round; }
.answer { font-size: clamp(17px, 0.5vw + 12px, 22px); line-height: 1.35; min-width: 0; }
.answer :deep(.katex) { font-size: var(--fs-math); }

.is-right .opt { background: color-mix(in srgb, var(--good) 12%, var(--panel)); box-shadow: inset 0 0 0 2px var(--good); }
.is-right .key { background: var(--good); color: #06240F; box-shadow: none; }
.is-struck .opt { background: color-mix(in srgb, var(--bad) 10%, var(--panel)); box-shadow: inset 0 0 0 2px var(--bad); }
.is-struck .key { background: var(--bad); color: #2A0905; box-shadow: none; }
.is-faded { opacity: 0.4; }
.sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
