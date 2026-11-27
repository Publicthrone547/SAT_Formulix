<script setup lang="ts">
// Today: what is waiting, one button to start, and each topic's progress as
// a strip of bubbles.
import { computed, watch } from "vue";
import { api } from "../api";
import { refresh, run, snap } from "../store";
import { countdown, formulasDue } from "../format";
import { useNow } from "../clock";
import Bubble from "../components/Bubble.vue";
import BubbleStrip from "../components/BubbleStrip.vue";

const now = useNow();
const t = computed(() => snap.value!.today);

const lead = computed(() =>
  t.value.firstRun ? `${t.value.totalCards} formulas, each one found in real Digital SAT questions.` : formulasDue(t.value.due),
);
const second = computed(() => {
  if (t.value.firstRun) return "";
  if (t.value.newReady === 1) return "1 new one is ready.";
  return t.value.newReady > 0 ? `${t.value.newReady} new ones are ready.` : "No new formulas left for today.";
});

const ahead = computed(() => t.value.due === 0 && t.value.newReady === 0);
const button = computed(() => {
  if (t.value.firstRun && t.value.newReady > 0) return `Start with ${t.value.newReady}`;
  return ahead.value ? "Study ahead" : "Study now";
});
const canStart = computed(() => !ahead.value || t.value.canAhead);

function start() {
  run(api.StartSession("", ahead.value ? "ahead" : "due"));
}
function startTopic(id: string) {
  run(api.StartSession(id, "due"));
}

function count(due: number, fresh: number): string {
  if (due > 0) return `${due} due`;
  if (fresh > 0) return `${fresh} new`;
  return "done";
}

const left = computed(() => (t.value.nextDueAt ? t.value.nextDueAt - now.value : 0));
// When the countdown runs out, ask for a fresh snapshot.
watch(
  () => t.value.nextDueAt > 0 && left.value <= 0,
  (due) => {
    if (due) refresh();
  },
);

const legend = [
  { mark: "empty", label: "new" },
  { mark: "half", label: "learning" },
  { mark: "filled", label: "known" },
  { mark: "struck", label: "trouble" },
  { mark: "aside", label: "set aside" },
];
</script>

<template>
  <section class="today">
    <p v-if="snap?.notice" class="notice">{{ snap.notice }}</p>
    <h1 class="lead">{{ lead }}</h1>
    <p v-if="second" class="second">{{ second }}</p>
    <p class="go">
      <button class="btn" type="button" :disabled="!canStart" @click="start">{{ button }}</button>
    </p>

    <ul class="topics">
      <li v-for="tp in t.topics ?? []" :key="tp.id">
        <button class="topic" type="button" @click="startTopic(tp.id)">
          <span class="name">{{ tp.name }}</span>
          <BubbleStrip :bubbles="tp.bubbles ?? []" />
          <span class="label count" :class="{ due: tp.due > 0 }">{{ count(tp.due, tp.new) }}</span>
        </button>
      </li>
    </ul>

    <footer class="foot">
      <p class="next soft">
        <template v-if="t.nextDueAt && left > 0">Next one comes back in {{ countdown(left) }}</template>
      </p>
      <ul class="legend" aria-label="Legend">
        <li v-for="l in legend" :key="l.label"><Bubble small :mark="l.mark" /> {{ l.label }}</li>
      </ul>
    </footer>
  </section>
</template>

<style scoped>
.today { display: flex; flex-direction: column; flex: 1; }
.notice { margin: 0 0 14px; color: var(--mark); font-size: 14px; }
.second { margin: 6px 0 0; font-size: 18px; color: var(--graphite-soft); }
.go { margin: 22px 0 30px; }
.go .btn { min-width: 160px; }

.topics { list-style: none; margin: 0; padding: 0; border-top: 1px solid var(--form-rule); }
.topics li { border-bottom: 1px solid var(--form-rule); }
.topic {
  width: 100%;
  display: grid;
  grid-template-columns: 210px 1fr 64px;
  align-items: center;
  gap: 18px;
  padding: 12px 8px;
  min-height: 48px;
  background: none;
  border: none;
  text-align: left;
  cursor: pointer;
}
.topic:hover { background: var(--form-tint); }
.topic:focus-visible { outline-offset: -2px; }
.name { font-size: 15px; font-weight: 500; line-height: 1.3; }
.count { text-align: right; color: var(--graphite-soft); }
.count.due { color: var(--graphite); }

.foot { margin-top: auto; padding-top: 22px; display: flex; align-items: baseline; justify-content: space-between; gap: 16px; flex-wrap: wrap; }
.next { margin: 0; min-height: 1.45em; font-variant-numeric: tabular-nums; }
.legend { list-style: none; margin: 0; padding: 0; display: flex; gap: 16px; font-size: 13px; font-stretch: 80%; color: var(--graphite-soft); }
.legend li { display: inline-flex; align-items: center; gap: 6px; }
</style>
