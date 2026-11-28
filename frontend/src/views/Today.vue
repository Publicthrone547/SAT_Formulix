<script setup lang="ts">
// Today: what is waiting, how far through the deck you are, the reminders,
// and each topic's progress as a strip of bubbles in its own colour.
import { computed, watch } from "vue";
import { api } from "../api";
import { refresh, run, snap } from "../store";
import { countdown, formulasDue } from "../format";
import { useNow } from "../clock";
import { paint } from "../palette";
import Bubble from "../components/Bubble.vue";
import BubbleStrip from "../components/BubbleStrip.vue";
import ReminderControls from "../components/ReminderControls.vue";

const now = useNow();
const t = computed(() => snap.value!.today);

const lead = computed(() =>
  t.value.firstRun ? `${t.value.totalCards} formulas, each one found in real Digital SAT questions.` : formulasDue(t.value.due),
);
const second = computed(() => {
  if (t.value.firstRun) return "Start with every one of them, or one topic at a time.";
  if (t.value.newReady === 1) return "1 new one is ready.";
  return t.value.newReady > 0 ? `${t.value.newReady} new ones are ready.` : "No new formulas left for today.";
});

const ahead = computed(() => t.value.due === 0 && t.value.newReady === 0);
const button = computed(() => {
  if (t.value.firstRun && t.value.newReady > 0) return `Start with ${t.value.newReady}`;
  return ahead.value ? "Study ahead" : "Study now";
});
const canStart = computed(() => !ahead.value || t.value.canAhead);
const eligible = computed(() => t.value.known + t.value.learning + t.value.trouble + t.value.new);

function start() {
  run(api.StartSession("", ahead.value ? "ahead" : "due", "choose"));
}
function startAll() {
  run(api.StartSession("", "all", "choose"));
}
function startTopic(id: string) {
  run(api.StartSession(id, "due", "choose"));
}

// The second section: write the formula yourself.
const writeAhead = computed(() => t.value.writeDue === 0 && t.value.writeNew === 0);
function startWrite() {
  run(api.StartSession("", writeAhead.value ? "ahead" : "due", "write"));
}
function startWriteAll() {
  run(api.StartSession("", "all", "write"));
}
function waiting(due: number, fresh: number): string {
  const parts: string[] = [];
  if (due) parts.push(`${due} due`);
  if (fresh) parts.push(`${fresh} new`);
  return parts.length ? parts.join(", ") : "Nothing waiting";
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

const stats = computed(() => [
  { mark: "filled", n: t.value.known, label: "known" },
  { mark: "half", n: t.value.learning, label: "learning" },
  { mark: "struck", n: t.value.trouble, label: "trouble" },
  { mark: "empty", n: t.value.new, label: "new" },
]);
const share = computed(() => (t.value.totalCards ? Math.round((100 * t.value.known) / t.value.totalCards) : 0));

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
    <div class="sections">
      <section class="sec choose" :style="paint('')">
        <header>
          <span class="ico" aria-hidden="true"><Bubble mark="empty" label="1" /><Bubble mark="filled" /><Bubble mark="empty" label="3" /></span>
          <h2>Choose</h2>
        </header>
        <p class="what">Pick the right formula out of four.</p>
        <p class="label wait">{{ waiting(t.due, t.newReady) }}</p>
        <div class="row">
          <button class="btn" type="button" :disabled="!canStart" @click="start">{{ button }}</button>
          <button class="btn ghost" type="button" :disabled="!eligible" @click="startAll">All {{ eligible }}</button>
        </div>
      </section>
      <section class="sec writesec" :style="paint('similar')">
        <header>
          <svg class="pen" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 20l1-4L16.5 4.5a2.1 2.1 0 0 1 3 3L8 19l-4 1z M14.5 6.5l3 3" /></svg>
          <h2>Write</h2>
        </header>
        <p class="what">Type the formula yourself, like 4/3pir^3.</p>
        <p class="label wait">{{ waiting(t.writeDue, t.writeNew) }}</p>
        <div class="row">
          <button class="btn" type="button" :disabled="writeAhead && !t.canAhead" @click="startWrite">{{ writeAhead ? "Write ahead" : "Write now" }}</button>
          <button class="btn ghost" type="button" :disabled="!t.writeTotal" @click="startWriteAll">All {{ t.writeTotal }}</button>
        </div>
      </section>
    </div>

    <div class="board">
      <section class="stats" aria-label="Progress">
        <p class="big"><span class="num">{{ t.known }}</span> of {{ t.totalCards }} known <span class="pct">{{ share }}%</span></p>
        <ul>
          <li v-for="st in stats" :key="st.label">
            <Bubble :mark="st.mark" />
            <span class="n">{{ st.n }}</span>
            <span class="l">{{ st.label }}</span>
          </li>
        </ul>
      </section>
      <ReminderControls compact />
    </div>

    <ul class="topics">
      <li v-for="tp in t.topics ?? []" :key="tp.id" :style="paint(tp.id)">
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
.sections { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin: 22px 0 16px; }
.sec { border: 2px solid var(--ink); padding: 16px 18px 18px; display: flex; flex-direction: column; gap: 8px; background: var(--ink-tint); }
.sec header { display: flex; align-items: center; gap: 12px; }
.sec h2 { margin: 0; font-size: 22px; font-weight: 700; color: var(--ink); }
.ico { display: inline-flex; gap: 3px; }
.ico :deep(.bubble) { --w: 20px; --h: 15px; }
.ico :deep(.num) { font-size: 10px; }
.pen { width: 26px; height: 26px; fill: none; stroke: var(--ink); stroke-width: 1.8; stroke-linejoin: round; stroke-linecap: round; }
.what { margin: 0; font-size: 15px; }
.wait { color: var(--graphite-soft); }
.sec .row { display: flex; gap: 8px; margin-top: 6px; flex-wrap: wrap; }
.sec .btn { flex: 1; min-width: 120px; }

.board { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: 28px; }
.stats { padding: 16px 18px; background: var(--graphite); color: #fff; display: flex; flex-direction: column; justify-content: space-between; gap: 14px; }
.big { margin: 0; font-size: 17px; font-weight: 600; }
.big .num { font-size: 40px; line-height: 1; font-weight: 700; font-stretch: 90%; color: var(--fill); font-variant-numeric: tabular-nums; margin-right: 4px; }
.pct { color: rgba(255, 255, 255, 0.6); font-weight: 500; margin-left: 4px; }
.stats ul { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; }
.stats li { --ink: rgba(255, 255, 255, 0.85); --bubble: var(--fill); display: flex; flex-direction: column; gap: 4px; }
.stats .n { font-size: 20px; font-weight: 700; font-variant-numeric: tabular-nums; }
.stats .l { font-size: 12px; font-stretch: 85%; color: rgba(255, 255, 255, 0.65); }

.topics { list-style: none; margin: 0; padding: 0; border-top: 1px solid #d8ddd6; }
.topics li { border-bottom: 1px solid #d8ddd6; position: relative; }
.topics li::before { content: ""; position: absolute; left: 0; top: 8px; bottom: 8px; width: 5px; background: var(--fill); }
.topic {
  width: 100%;
  display: grid;
  grid-template-columns: 236px 1fr 64px;
  align-items: center;
  gap: 18px;
  padding: 12px 8px 12px 18px;
  min-height: 48px;
  background: none;
  border: none;
  text-align: left;
  cursor: pointer;
}
.topic:hover { background: var(--ink-tint); }
.topic:focus-visible { outline-offset: -2px; }
.name { font-size: 15px; font-weight: 600; line-height: 1.3; color: var(--ink); }
.count { text-align: right; color: var(--graphite-soft); }
.count.due { color: var(--ink); font-weight: 700; }

.foot { margin-top: auto; padding-top: 22px; display: flex; align-items: baseline; justify-content: space-between; gap: 16px; flex-wrap: wrap; }
.next { margin: 0; min-height: 1.45em; font-variant-numeric: tabular-nums; }
.legend { list-style: none; margin: 0; padding: 0; display: flex; gap: 16px; font-size: 13px; font-stretch: 80%; color: var(--graphite-soft); }
.legend li { display: inline-flex; align-items: center; gap: 6px; }

@media (max-width: 760px) {
  .board, .sections { grid-template-columns: 1fr; }
}
</style>
