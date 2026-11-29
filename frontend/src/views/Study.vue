<script setup lang="ts">
// A study session: the question, then the verdict and when it comes back.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { api, type SessionView } from "../api";
import { run, snap, view } from "../store";
import { countdown, formatMinutes, otherMinutes } from "../format";
import { useNow } from "../clock";
import Board from "../components/Board.vue";
import OptionTile from "../components/OptionTile.vue";
import RepeatBar from "../components/RepeatBar.vue";
import Rich from "../components/Rich.vue";
import SessionBar from "../components/SessionBar.vue";
import LangSwitch from "../components/LangSwitch.vue";
import Figure from "../figures/Figure.vue";
import WriteBox from "../components/WriteBox.vue";
import TaskPanel from "../components/TaskPanel.vue";
import { box, reportOnce } from "../diag";
import { lang, pl, tr } from "../i18n";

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
// An item looked at again: it is graded and scheduled, so it only shows.
const review = computed(() => !!props.s.review);
const showBar = computed(() => !review.value && (isNote.value || !!fb.value));

// The practice tasks of the formula on screen, in a panel at the side.
const tasksOpen = ref(false);
const taskCount = computed(() => (item.value?.kind === "card" ? (item.value.tasks ?? 0) : 0));
const tasksShown = computed(() => tasksOpen.value && !props.s.ended && !!item.value && !isNote.value);
function toggleTasks() {
  if (tasksOpen.value || taskCount.value) tasksOpen.value = !tasksOpen.value;
}

// A new item: select its suggestion. A verdict: select the suggestion, arm
// the keys after 250 ms and move focus to Next.
watch(
  () => [item.value?.key, !!fb.value] as const,
  async ([key, answered], old) => {
    otherError.value = "";
    selected.value = Math.max(0, props.s.suggested);
    busy.value = false;
    if (!key) return;
    if (review.value) {
      await nextTick();
      nextBtn.value?.focus();
      return;
    }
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
      otherError.value = tr("Enter a number of minutes, hours or days.", "Введи число минут, часов или дней.");
      return;
    }
  }
  busy.value = true;
  await run(api.Confirm(minutes));
  busy.value = false;
}

// One question back or forward. Forward from an answered one confirms it,
// like Next; from an unanswered one it stays open and comes up again.
async function step(delta: number) {
  if (busy.value) return;
  if (delta > 0 && showBar.value && !isNote.value) return confirm();
  if (delta < 0 ? !props.s.canBack : !props.s.canForward) return;
  busy.value = true;
  await run(api.Move(delta));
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
  // ⌘[ and ⌘] step through the questions anywhere, even while typing.
  if (e.metaKey && !e.ctrlKey && !e.altKey && (e.code === "BracketLeft" || e.code === "BracketRight")) {
    e.preventDefault();
    step(e.code === "BracketLeft" ? -1 : 1);
    return;
  }
  if (e.metaKey || e.ctrlKey || e.altKey) return;
  const t = e.target as HTMLElement | null;
  const typing = !!t && (t.tagName === "INPUT" || t.tagName === "SELECT" || t.tagName === "TEXTAREA");
  if (e.key === "Escape") {
    e.preventDefault();
    if (tasksShown.value) tasksOpen.value = false;
    else leave();
    return;
  }
  if (typing) return;
  // The arrows step too, except where they choose an interval.
  if (!showBar.value && (e.key === "ArrowLeft" || e.key === "ArrowRight")) {
    e.preventDefault();
    step(e.key === "ArrowLeft" ? -1 : 1);
    return;
  }
  if (props.s.ended) return;
  if (e.code === "KeyT") {
    e.preventDefault();
    toggleTasks();
    return;
  }
  if (review.value) {
    if ((e.key === "Enter" || e.key === " ") && !(t && t.tagName === "BUTTON")) {
      e.preventDefault();
      step(1);
    }
    return;
  }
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

onMounted(() => {
  window.addEventListener("keydown", onKey);
  reportOnce(`study-${props.s.kind}`, () => {
    const cols = getComputedStyle(document.querySelector(".opts") ?? document.body).gridTemplateColumns.split(" ").length;
    return `study kind=${props.s.kind} window=${innerWidth}x${innerHeight} question=${box(".study .q")} tiles=${document.querySelectorAll(".study .tile").length} columns=${cols} write=${box(".study .entry")} dock=${box(".study .dock")} mini=${box(".study .mini .board")}`;
  });
});
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));

const reviewLine = computed(() => {
  if (!props.s.minutes) return tr("Already done.", "Уже пройдено.");
  return `${tr("Already answered. It comes back in", "Уже отвечено. Вернётся через")} ${formatMinutes(props.s.minutes, lang.value)}.`;
});
const nextLabel = computed(() => (isNote.value ? tr("Mark as read", "Прочитано") : tr("Next", "Дальше")));

// Momentum: right answers in a row, the board as it fills, and the cells
// this session touched.
const rail = computed(() => props.s.rail ?? []);
const combo = computed(() => {
  let n = 0;
  for (let i = rail.value.length - 1; i >= 0; i--) {
    const m = rail.value[i];
    if (m === "current" || m === "ahead" || m === "read") continue;
    if (m !== "right") break;
    n++;
  }
  return n;
});
const board = computed(() => snap.value?.today ?? null);
const litAtStart = board.value?.lit ?? 0;
const gained = computed(() => Math.max(0, (board.value?.lit ?? 0) - litAtStart));
const touched = ref<string[]>([]);
watch(
  () => item.value?.id,
  (id) => {
    if (id && item.value?.kind === "card" && !touched.value.includes(id)) touched.value.push(id);
  },
  { immediate: true },
);
const end = computed(() => props.s.ended);
const missed = computed(() => end.value?.missed ?? []);
const headline = computed(() => {
  const e = end.value;
  if (!e || !e.answered) return tr("Session done.", "Сессия окончена.");
  return e.right === e.answered ? tr("Every one right.", "Все верно.") : tr("Session done.", "Сессия окончена.");
});
const nextIn = computed(() => {
  const at = end.value?.nextDueAt ?? 0;
  if (!at) return "";
  if (at <= now.value) return tr("Some formulas are due again now.", "Часть формул уже пора повторить.");
  return `${tr("Next one comes back in", "Следующая вернётся через")} ${countdown(at - now.value, lang.value)}`;
});
</script>

<template>
  <section class="study">
    <header class="top drag">
      <button class="leave" type="button" @click="leave"><span class="kbd">esc</span> {{ tr("Leave", "Выйти") }}</button>
      <span class="where">{{ end ? s.topicName : item?.topicName || s.topicName }}</span>
      <span v-if="s.kind === 'write'" class="tag">{{ tr("Write", "Письмо") }}</span>
      <span v-if="item?.sheet && fb" class="tag">{{ tr("On the reference sheet", "Есть в справочном листе") }}</span>
      <span class="grow" />
      <span v-if="combo >= 2 && !review" :key="combo" class="combo"><span class="num">{{ combo }}</span> {{ tr("in a row", "подряд") }}</span>
      <nav class="steps" :aria-label="tr('Questions', 'Вопросы')">
        <button class="step" type="button" :disabled="!s.canBack || busy" :title="tr('Previous question (⌘[)', 'Предыдущий вопрос (⌘[)')" :aria-label="tr('Previous question', 'Предыдущий вопрос')" @click="step(-1)">
          <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M12.5 4.5L7 10l5.5 5.5" /></svg>
        </button>
        <span class="count num">{{ end ? tr("End", "Конец") : isNote ? tr("Note", "Заметка") : `${s.index} / ${s.total}` }}</span>
        <button class="step" type="button" :disabled="busy || !(s.canForward || (showBar && !isNote))" :title="tr('Next question (⌘])', 'Следующий вопрос (⌘])')" :aria-label="tr('Next question', 'Следующий вопрос')" @click="step(1)">
          <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M7.5 4.5L13 10l-5.5 5.5" /></svg>
        </button>
      </nav>
      <LangSwitch />
    </header>
    <SessionBar :rail="rail" />

    <div v-if="end" class="stage end scroll">
      <div class="endmain">
        <p class="score">
          <span class="big num">{{ end.right }}</span>
          <span class="of">{{ tr(`of ${end.answered} right`, `из ${end.answered} верно`) }}</span>
        </p>
        <h1 class="endh">{{ headline }}</h1>
        <p v-if="board" class="dim">
          <template v-if="lang === 'ru'"><template v-if="gained">{{ pl(gained, "", "", "Зажглась", "Зажглись", "Зажглось") }} {{ gained }} {{ pl(gained, "", "", "новая клетка", "новые клетки", "новых клеток") }}. </template>На доске горят {{ board.lit }} из {{ board.totalCards }}.</template>
          <template v-else><template v-if="gained">{{ gained }} new {{ gained === 1 ? "cell" : "cells" }} lit. </template>{{ board.lit }} of {{ board.totalCards }} on the board.</template>
        </p>

        <section v-if="missed.length" class="missed">
          <h2>{{ tr("Missed", "Ошибки") }}</h2>
          <ul>
            <li v-for="m in missed" :key="m.title">
              <span class="mt">{{ m.title }}</span>
              <Rich class="ma" :html="m.answer" />
            </li>
          </ul>
        </section>

        <p v-if="nextIn" class="faint small num">{{ nextIn }}</p>

        <div class="endacts">
          <button v-if="end.moreNew > 0" class="btn" type="button" @click="start('more')">{{ tr(`Learn ${end.moreNew} more new`, `Ещё ${end.moreNew} новых`) }}</button>
          <button v-if="end.canAhead" class="btn" :class="{ quiet: end.moreNew > 0 }" type="button" @click="start('ahead')">{{ tr("Study ahead", "Повторить заранее") }}</button>
          <button class="btn quiet" type="button" @click="start('all')">{{ tr("Go through all", "Пройти все") }}</button>
          <button class="btn quiet" type="button" @click="leave">{{ tr("Back to today", "На главную") }}</button>
        </div>
      </div>
      <aside v-if="board" class="endboard"><Board :ringed="touched" /></aside>
    </div>

    <template v-else-if="item">
      <div class="body">
      <div class="stage scroll" :class="{ aside: tasksShown, tabbed: taskCount > 0 && !tasksShown }">
        <div :key="item.key" class="q">
          <div class="stem" :class="{ withfig: item.fig }">
            <div>
              <h1 v-if="item.reverse" class="prompt">{{ tr("What does this formula give?", "Что даёт эта формула?") }}</h1>
              <Rich v-else tag="h1" class="prompt" :html="item.stem" />
              <Rich v-if="item.reverse" class="formula" :html="item.formula" />
            </div>
            <Figure v-if="item.fig" :id="item.fig" />
          </div>

          <Rich v-if="isNote" tag="p" class="notebody" :html="item.body" />
          <WriteBox v-else-if="item.write" :item="item" :fb="fb" />
          <ol v-else class="opts">
            <OptionTile
              v-for="(o, i) in options"
              :key="i"
              :n="i + 1"
              :html="o"
              :state="rowState(i)"
              :locked="!!fb"
              @choose="choose(i)"
            />
          </ol>

          <p class="verdict" aria-live="polite">
            <template v-if="fb">
              <strong v-if="fb.correct" class="ok">{{ tr("Correct.", "Верно.") }}</strong>
              <strong v-else-if="item.write" class="no">{{ fb.written ? tr("Not quite.", "Не совсем.") : tr("Here it is.", "Вот она.") }}</strong>
              <strong v-else class="no">{{ tr(`Not quite. The answer is ${fb.right + 1}.`, `Не совсем. Верный ответ — ${fb.right + 1}.`) }}</strong>
              <Rich v-if="fb.why" class="why" :html="fb.why" />
            </template>
          </p>
        </div>

        <aside v-if="board && !tasksShown" class="mini">
          <div class="box"><Board :current="item.kind === 'card' ? item.id : ''" /></div>
          <p class="small dim num">{{ tr(`${board.lit} of ${board.totalCards} lit`, `${board.lit} из ${board.totalCards} горят`) }}</p>
        </aside>
      </div>
      <button v-if="taskCount > 0 && !tasksShown" class="tasktab" type="button" :title="tr('Tasks with this formula (T)', 'Задачи с этой формулой (T)')" @click="toggleTasks">
        <span>{{ tr("Tasks", "Задачи") }}</span><span class="num n">{{ taskCount }}</span>
      </button>
      <TaskPanel v-if="tasksShown" class="tasks" :card="item.id" @close="tasksOpen = false" />
      </div>

      <footer class="dock">
        <template v-if="showBar">
          <RepeatBar
            v-model:value="otherValue"
            v-model:unit="otherUnit"
            :chips="chips"
            :selected="selected"
            @select="(i) => (selected = i)"
            @submit="confirm"
          />
          <p v-if="otherError" class="err">{{ otherError }}</p>
        </template>
        <p v-else-if="review" class="hintline">{{ reviewLine }}</p>
        <p v-else class="hintline">
          <template v-if="item.write">{{ tr("Type the formula, then press", "Напиши формулу и нажми") }} <span class="kbd">↵</span> {{ tr("to check.", "для проверки.") }}</template>
          <template v-else>{{ tr("Press", "Нажми") }} <span class="kbd">1</span><span class="kbd">2</span><span class="kbd">3</span><span class="kbd">4</span> {{ tr("to answer.", "чтобы ответить.") }}</template>
        </p>
        <div class="actions">
          <button v-if="s.canUndo" class="link undo" type="button" @click="undo">{{ tr("Undo", "Отменить") }} <span class="kbd">Z</span></button>
          <button v-if="review" ref="nextBtn" class="btn quiet next" type="button" :disabled="busy || !s.canForward" @click="step(1)">
            {{ tr("Next", "Дальше") }} <span class="kbd">↵</span>
          </button>
          <button v-else-if="showBar" ref="nextBtn" class="btn next" type="button" :disabled="busy" @click="confirm">
            {{ nextLabel }} <span class="kbd">↵</span>
          </button>
        </div>
      </footer>
    </template>
  </section>
</template>

<style scoped>
.study { height: 100vh; display: flex; flex-direction: column; }

.top {
  height: 52px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 0 var(--pad) 0 92px; /* room for the window's traffic lights */
}
.leave { background: none; border: none; padding: 0; color: var(--text-2); display: inline-flex; align-items: center; gap: 8px; font-weight: 500; cursor: pointer; }
.leave:hover { color: var(--text); }
.where { font-weight: 600; margin-left: 6px; }
.tag { font-size: 12px; padding: 3px 9px; border-radius: 999px; background: var(--panel-2); color: var(--text-2); }
.grow { flex: 1; }
.combo { color: var(--amber); font-weight: 700; font-size: 14px; animation: bump 260ms var(--ease); }
.combo .num { font-size: 18px; }
@keyframes bump { from { transform: scale(1.4); } }
.steps { display: flex; align-items: center; gap: 2px; }
.step { width: 32px; height: 32px; display: grid; place-items: center; padding: 0; border: none; border-radius: 8px; background: none; color: var(--text-2); cursor: pointer; }
.step:not(:disabled):hover { background: var(--panel-2); color: var(--text); }
.step:disabled { opacity: 0.3; cursor: default; }
.step svg { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
.count { color: var(--text-2); font-weight: 600; min-width: 4.2em; text-align: center; white-space: nowrap; }

/* The question, and the tasks beside it. */
.body { flex: 1; min-height: 0; display: flex; position: relative; overflow: hidden; }
.body > .stage { flex: 1; min-width: 0; }
.stage.tabbed { padding-right: max(var(--pad), 56px); }
.tasks { flex: none; width: clamp(340px, 34vw, 520px); animation: slide 180ms var(--ease); }
@keyframes slide { from { transform: translateX(24px); opacity: 0; } }
@media (max-width: 999px) {
  /* No room for both: the tasks lie over the right half of the question. */
  .tasks { position: absolute; inset: 0 0 0 auto; width: min(56vw, 460px); box-shadow: -24px 0 48px rgba(0, 0, 0, 0.5); }
}
.tasktab {
  position: absolute;
  right: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 40px;
  padding: 16px 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  border: none;
  border-radius: 12px 0 0 12px;
  background: var(--panel-2);
  box-shadow: inset 0 0 0 1px var(--line-2);
  color: var(--text);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}
.tasktab span:first-child { writing-mode: vertical-rl; transform: rotate(180deg); }
.tasktab .n { color: var(--amber); font-weight: 700; }
.tasktab:hover { background: #232A35; }

.stage {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--pad);
  align-content: start;
  padding: clamp(18px, calc(13vh - 60px), 130px) var(--pad) var(--gap);
}
.mini { display: none; }
@media (min-width: 1100px) {
  .stage:not(.end):not(.aside) { grid-template-columns: minmax(0, 1fr) clamp(200px, 19vw, 300px); }
  .mini { display: flex; flex-direction: column; gap: 10px; align-self: start; }
}
.mini .box { width: 100%; aspect-ratio: 1; }

.q { min-width: 0; max-width: 1240px; container-type: inline-size; animation: show 120ms linear; }
@keyframes show { from { opacity: 0; } }
.stem { display: grid; grid-template-columns: minmax(0, 1fr); gap: 24px; align-items: start; margin-bottom: clamp(18px, 3.6vh, 40px); }
.stem.withfig { grid-template-columns: minmax(0, 1fr) auto; }
.prompt { font-size: var(--fs-prompt); font-weight: 700; line-height: 1.2; text-wrap: balance; }
.prompt :deep(.katex) { font-size: 1.05em; }
.formula { display: inline-block; margin-top: 18px; padding: 16px 22px; border-radius: 14px; background: var(--panel); box-shadow: inset 0 0 0 1.5px var(--line-2); }
.formula :deep(.katex) { font-size: calc(var(--fs-math) * 1.15); }

.opts { display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; }
@container (min-width: 860px) {
  .opts { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
}
.notebody { font-size: clamp(17px, 1.3vw, 22px); line-height: 1.6; max-width: 68ch; }
.notebody :deep(.katex) { font-size: 1.1em; }

.verdict { min-height: 3.2em; margin-top: 16px; max-width: 84ch; line-height: 1.5; font-size: 16px; }
.ok { color: var(--good); font-weight: 700; }
.no { color: var(--bad); font-weight: 700; }
.why { margin-left: 6px; }

.dock {
  flex: none;
  min-height: 78px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px 24px;
  padding: 14px var(--pad);
  background: var(--panel);
  border-top: 1px solid var(--line);
}
.hintline { color: var(--text-2); display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.actions { margin-left: auto; display: flex; align-items: center; gap: 22px; }
.undo { display: inline-flex; align-items: center; gap: 8px; }
.next { height: 48px; min-width: 150px; font-size: 16px; }
.err { color: var(--bad); font-size: 13px; }

/* The end of a session. */
.stage.end { align-content: center; }
@media (min-width: 900px) {
  .stage.end { grid-template-columns: minmax(0, 1fr) minmax(240px, 38vh); align-items: center; }
}
.endmain { display: flex; flex-direction: column; gap: 14px; min-width: 0; max-width: 760px; }
.score { display: flex; align-items: baseline; gap: 14px; }
.big { font-size: clamp(72px, 10vw, 140px); line-height: 0.86; font-weight: 800; font-stretch: 78%; color: var(--amber); }
.of { font-size: clamp(18px, 1.8vw, 28px); font-weight: 600; }
.endh { font-size: clamp(22px, 2vw, 32px); font-weight: 700; }
.missed h2 { font-size: 13px; font-weight: 600; color: var(--text-3); margin-bottom: 6px; }
.missed ul { border-top: 1px solid var(--line); max-height: 34vh; overflow-y: auto; }
.missed li { display: flex; justify-content: space-between; align-items: center; gap: 24px; padding: 10px 0; border-bottom: 1px solid var(--line); }
.mt { font-weight: 500; }
.ma :deep(.katex) { font-size: 20px; }
.endacts { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 10px; }
.endboard { display: none; }
@media (min-width: 900px) {
  .endboard { display: block; width: 100%; aspect-ratio: 1; }
}
</style>
