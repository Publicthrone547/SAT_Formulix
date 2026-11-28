<script setup lang="ts">
// A study session: the question, then the verdict and when it comes back.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { api, type SessionView } from "../api";
import { run, view } from "../store";
import { countdown, otherMinutes } from "../format";
import { useNow } from "../clock";
import Bubble from "../components/Bubble.vue";
import OptionRow from "../components/OptionRow.vue";
import RepeatBar from "../components/RepeatBar.vue";
import Rich from "../components/Rich.vue";
import TimingRail from "../components/TimingRail.vue";
import Figure from "../figures/Figure.vue";
import WriteBox from "../components/WriteBox.vue";

const props = defineProps<{ s: SessionView }>();

const selected = ref(0);
const otherValue = ref("2");
const otherUnit = ref<"minutes" | "hours" | "days">("days");
const otherError = ref("");
const armedAt = ref(0);
const busy = ref(false);
const nextBtn = ref<HTMLButtonElement | null>(null);
const now = useNow();

const item = computed(() => props.s.item);
const chips = computed(() => props.s.chips ?? []);
const options = computed(() => item.value?.options ?? []);
const fb = computed(() => props.s.feedback);
const isNote = computed(() => item.value?.kind === "note");
const showBar = computed(() => isNote.value || !!fb.value);

// A new item: select its suggestion. A verdict: select the suggestion, arm
// the keys after 250 ms and move focus to Next.
watch(
  () => [item.value?.key, !!fb.value] as const,
  async ([key, answered], old) => {
    otherError.value = "";
    selected.value = Math.max(0, props.s.suggested);
    busy.value = false;
    if (!key) return;
    const fresh = !old || old[0] !== key;
    if (answered || isNote.value) {
      armedAt.value = performance.now() + (fresh && isNote.value ? 0 : 250);
      await nextTick();
      nextBtn.value?.focus();
    } else if (fresh && !item.value?.write) {
      (document.activeElement as HTMLElement | null)?.blur();
    }
  },
  { immediate: true },
);

function rowState(i: number): string {
  const f = fb.value;
  if (!f) return "idle";
  if (i === f.right) return "right";
  if (i === f.chosen) return "struck";
  return "faded";
}

async function choose(i: number) {
  if (busy.value || fb.value || isNote.value || !item.value) return;
  busy.value = true;
  await run(api.Answer(i));
  busy.value = false;
}

async function confirm() {
  if (busy.value || !showBar.value || performance.now() < armedAt.value) return;
  const chip = chips.value[selected.value];
  if (!chip) return;
  let minutes = chip.minutes;
  if (minutes === -1) {
    minutes = otherMinutes(otherValue.value, otherUnit.value);
    if (!minutes) {
      otherError.value = "Enter a number of minutes, hours or days.";
      return;
    }
  }
  busy.value = true;
  await run(api.Confirm(minutes));
  busy.value = false;
}

async function undo() {
  if (!props.s.canUndo || busy.value) return;
  busy.value = true;
  await run(api.Undo());
  busy.value = false;
}

async function leave() {
  await run(api.LeaveSession());
  view.value = "today";
}

async function start(mode: string) {
  await run(api.StartSession("", mode, props.s.kind || "choose"));
}

function onKey(e: KeyboardEvent) {
  if (e.metaKey || e.ctrlKey || e.altKey) return;
  const t = e.target as HTMLElement | null;
  const typing = !!t && (t.tagName === "INPUT" || t.tagName === "SELECT" || t.tagName === "TEXTAREA");
  if (e.key === "Escape") {
    e.preventDefault();
    leave();
    return;
  }
  if (typing || props.s.ended) return;
  if (e.key === "z" || e.key === "Z") {
    if (props.s.canUndo) {
      e.preventDefault();
      undo();
    }
    return;
  }
  if (!showBar.value) {
    if (item.value?.write) return;
    const n = Number(e.key);
    if (n >= 1 && n <= options.value.length) {
      e.preventDefault();
      choose(n - 1);
    }
    return;
  }
  if (performance.now() < armedAt.value) {
    e.preventDefault();
    return;
  }
  const count = chips.value.length;
  if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
    e.preventDefault();
    selected.value = (selected.value + (e.key === "ArrowRight" ? 1 : count - 1)) % count;
  } else if (/^[1-9]$/.test(e.key) && Number(e.key) <= count) {
    e.preventDefault();
    selected.value = Number(e.key) - 1;
  } else if (e.key === "o" || e.key === "O") {
    e.preventDefault();
    selected.value = chips.value.findIndex((c) => c.minutes === -1);
  } else if ((e.key === "Enter" || e.key === " ") && !(t && t.tagName === "BUTTON")) {
    e.preventDefault();
    confirm();
  }
}

onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));

const nextLabel = computed(() => (isNote.value ? "Mark as read" : "Next"));
const end = computed(() => props.s.ended);
const nextIn = computed(() => {
  const at = end.value?.nextDueAt ?? 0;
  if (!at) return "";
  return at <= now.value ? "Some formulas are due again now." : `Next one comes back in ${countdown(at - now.value)}`;
});
</script>

<template>
  <section class="study">
    <TimingRail :rail="s.rail ?? []" />

    <template v-if="end">
      <header class="head">
        <span class="label">{{ s.topicName }}</span>
      </header>
      <h1 class="lead">{{ end.answered && end.right === end.answered ? "Every one right." : "Session done." }}</h1>
      <p class="tally"><span class="score">{{ end.right }}</span> of {{ end.answered }} right</p>

      <section v-if="end.missed?.length" class="missed">
        <h2 class="label">Missed</h2>
        <ul>
          <li v-for="m in end.missed" :key="m.title">
            <span class="mt">{{ m.title }}</span>
            <Rich class="ma" :html="m.answer" />
          </li>
        </ul>
      </section>

      <p v-if="nextIn" class="soft nextline">{{ nextIn }}</p>

      <div class="endactions">
        <button v-if="end.canAhead" class="btn" type="button" @click="start('ahead')">Study ahead</button>
        <button v-if="end.moreNew > 0" class="btn" type="button" @click="start('more')">
          Learn {{ end.moreNew }} more new
        </button>
        <button class="btn ghost" type="button" @click="start('all')">Go through all</button>
        <button class="link" type="button" @click="leave">Back to today</button>
      </div>
    </template>

    <template v-else-if="item">
      <header class="head">
        <span class="label">{{ item.topicName || s.topicName }}</span>
        <span class="right">
          <span v-if="item.sheet && fb" class="label sheetnote">On the reference sheet</span>
          <span class="label count">{{ isNote ? "Note" : `${s.index} of ${s.total}` }}</span>
          <span v-if="s.kind === 'write'" class="label mode">Write</span>
          <button class="link" type="button" @click="leave">Leave</button>
        </span>
      </header>

      <div :key="item.key" class="body">
        <div class="stemrow" :class="{ withfig: item.fig }">
          <Rich tag="h1" class="prompt" :html="item.stem" />
          <Figure v-if="item.fig" :id="item.fig" />
        </div>
        <Rich v-if="item.reverse" class="formula" :html="item.formula" />

        <Rich v-if="isNote" tag="p" class="notebody" :html="item.body" />
        <WriteBox v-else-if="item.write" :item="item" :fb="fb" />
        <ol v-else class="opts">
          <OptionRow
            v-for="(o, i) in options"
            :key="i"
            :n="i + 1"
            :html="o"
            :state="rowState(i)"
            :chosen="fb?.chosen === i"
            :locked="!!fb"
            @choose="choose(i)"
          />
        </ol>
      </div>

      <p class="verdict" aria-live="polite">
        <template v-if="fb">
          <strong v-if="fb.correct" class="ok">Correct.</strong>
          <strong v-else-if="item.write" class="no">{{ fb.written ? "Not quite." : "Here it is." }}</strong>
          <strong v-else class="no">Not quite. The answer is {{ fb.right + 1 }}.</strong>
          <Rich v-if="fb.why" class="why" :html="fb.why" />
        </template>
      </p>

      <footer class="foot" :class="{ off: !showBar }" :aria-hidden="!showBar">
        <RepeatBar
          v-model:value="otherValue"
          v-model:unit="otherUnit"
          :chips="chips"
          :selected="selected"
          @select="(i) => (selected = i)"
          @submit="confirm"
        />
        <p v-if="otherError" class="err">{{ otherError }}</p>
        <div class="actions">
          <button v-if="s.canUndo" class="link" type="button" @click="undo">Undo</button>
          <button ref="nextBtn" class="btn next" type="button" :disabled="busy || !showBar" @click="confirm">
            {{ nextLabel }}
          </button>
        </div>
      </footer>
    </template>
    <Bubble v-else mark="empty" />
  </section>
</template>

<style scoped>
.study { display: flex; flex-direction: column; flex: 1; min-height: 0; }
.head {
  display: flex;
  align-items: center;
  gap: 16px;
  margin: -34px -32px 26px;
  padding: 14px 32px;
  min-height: 52px;
  background: var(--ink);
  color: #fff;
}
.head .label { color: #fff; font-size: 14px; font-weight: 600; }
.head .link { color: #fff; }
.head :focus-visible { outline-color: #fff; }
.head .right { margin-left: auto; display: flex; align-items: center; gap: 18px; }
.head > .link { margin-left: auto; }
.mode.label { background: rgba(255, 255, 255, 0.2); padding: 2px 8px; border-radius: 999px; }
.sheetnote.label { color: rgba(255, 255, 255, 0.8); font-weight: 500; }
.count { min-width: 4.5em; text-align: right; font-variant-numeric: tabular-nums; }

.body { animation: show 100ms linear; }
@keyframes show { from { opacity: 0; } }
.stemrow { display: grid; grid-template-columns: 1fr; gap: 24px; align-items: start; margin-bottom: 22px; }
.stemrow.withfig { grid-template-columns: 1fr 200px; }
.prompt :deep(.katex) { font-size: 1.05em; }
.formula {
  display: block;
  font-size: 30px;
  margin: -6px 0 22px;
  padding: 12px 18px;
  border-left: 4px solid var(--fill);
  background: var(--ink-tint);
}
.formula :deep(.katex) { font-size: 30px; }
.opts { margin: 0; padding: 0; border-top: 2px solid var(--ink); border-bottom: 2px solid var(--ink); }
.notebody { font-size: 17px; line-height: 1.6; max-width: 62ch; margin: 0; }
.notebody :deep(.katex) { font-size: 1.1em; }

.verdict { min-height: 3.2em; margin: 16px 0 0; max-width: 64ch; line-height: 1.5; }
.ok { color: var(--right); font-weight: 700; }
.no { color: var(--mark); font-weight: 700; }
.why { margin-left: 6px; }

.foot {
  margin-top: auto;
  padding-top: 18px;
  border-top: 1px solid var(--ink-rule);
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.foot.off { visibility: hidden; }
.actions { display: flex; justify-content: flex-end; align-items: center; gap: 24px; }
.next { min-width: 140px; }
.err { margin: 0; color: var(--mark); font-size: 14px; }

.tally { font-size: 20px; margin: 10px 0 26px; font-weight: 600; }
.score { font-size: 56px; line-height: 1; font-weight: 700; font-stretch: 88%; color: var(--ink); margin-right: 6px; font-variant-numeric: tabular-nums; }
.missed h2 { margin: 0 0 6px; }
.missed ul { list-style: none; margin: 0 0 24px; padding: 0; border-top: 1px solid var(--ink-rule); }
.missed li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 24px;
  padding: 12px 0;
  border-bottom: 1px solid var(--ink-rule);
}
.mt { font-weight: 500; }
.ma :deep(.katex) { font-size: 20px; }

.endactions { margin-top: auto; display: flex; align-items: center; gap: 14px; padding-top: 18px; border-top: 1px solid var(--ink-rule); }
.endactions .link { margin-left: auto; }
.nextline { margin: 0 0 20px; }
@media (max-height: 720px) {
  .head { margin: -18px -28px 14px; padding: 10px 28px; min-height: 44px; }
  .stemrow { margin-bottom: 12px; }
  .stemrow.withfig { grid-template-columns: 1fr 160px; }
  .stemrow :deep(.fig) { width: 160px; height: 120px; }
  .verdict { margin-top: 10px; min-height: 3em; }
  .foot { padding-top: 12px; gap: 10px; }
}
</style>
