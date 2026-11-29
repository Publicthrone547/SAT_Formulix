<script setup lang="ts">
// Today: the board of every formula, and what to do next. Choosing a topic
// narrows both sections, Choose and Write, to it.
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { api } from "../api";
import { focusCard, refresh, run, scope, snap, view } from "../store";
import { countdown } from "../format";
import { useNow } from "../clock";
import { cellWords, wake, type Cell } from "../board";
import Board from "../components/Board.vue";
import ReminderControls from "../components/ReminderControls.vue";
import { box, reportOnce } from "../diag";
import { lang, pl, tr } from "../i18n";

const now = useNow();
const t = computed(() => snap.value!.today);
const topics = computed(() => t.value.topics ?? []);
const sel = computed(() => topics.value.find((x) => x.id === scope.value) ?? null);

const playWake = !wake.played;
wake.played = true;

// The headline: how much of the board is lit.
const sub = computed(() => {
  const { lit, totalCards: total, known, trouble } = t.value;
  if (lang.value === "ru") {
    if (lit === 0) return "Каждая формула, на которую ты ответишь, зажигает клетку. Зажги их все.";
    const work = trouble ? `, ${trouble} ${pl(trouble, "", "", "трудная", "трудные", "трудных")}` : "";
    if (lit < total) return `${total - lit} ещё не горят. ${known} ${pl(known, "", "", "выучена", "выучены", "выучено")}${work}.`;
    return known < total ? `Горит вся доска. Выучено ${known}${work}.` : "Горит вся доска, и каждая формула выучена.";
  }
  if (lit === 0) return "Every formula you answer lights a cell. Light all of them.";
  const work = trouble ? `, ${trouble} ${trouble === 1 ? "needs" : "need"} work` : "";
  if (lit < total) return `${total - lit} still dark. ${known} solid${work}.`;
  return known < total ? `The whole board is lit. ${known} solid so far${work}.` : "The whole board is lit, and every cell is solid.";
});

// The cell under the pointer, and the topic a chip is pointing at.
const hover = ref<Cell | null>(null);
const hoverTopic = ref("");
function pick(c: Cell) {
  focusCard.value = c.id;
  view.value = "library";
}

// The two sections.
type Kind = "choose" | "write";
const counts = computed(() => {
  const s = sel.value;
  return {
    choose: { due: s ? s.due : t.value.due, fresh: s ? s.new : t.value.newReady, total: s ? (s.bubbles ?? []).filter((b) => b.status !== "aside").length : t.value.known + t.value.learning + t.value.trouble + t.value.new },
    write: { due: s ? s.writeDue : t.value.writeDue, fresh: s ? s.writeNew : t.value.writeNew, total: s ? s.writable : t.value.writeTotal },
  };
});
function waiting(k: Kind): string {
  const { due, fresh } = counts.value[k];
  const parts: string[] = [];
  if (due) parts.push(tr(`${due} due`, `${due} повторить`));
  if (fresh) parts.push(tr(`${fresh} new`, `${fresh} ${pl(fresh, "", "", "новая", "новые", "новых")}`));
  return parts.length ? parts.join(", ") : tr("nothing waiting", "ничего не ждёт");
}
const idle = (k: Kind) => counts.value[k].due + counts.value[k].fresh === 0;
function start(k: Kind) {
  if (!counts.value[k].total) return;
  run(api.StartSession(scope.value, idle(k) ? "ahead" : "due", k));
}
function startAll(k: Kind) {
  if (!counts.value[k].total) return;
  run(api.StartSession(scope.value, "all", k));
}

const today = computed(() => {
  const a = t.value.answeredToday;
  return { answered: a, right: a ? Math.round((100 * t.value.rightToday) / a) : 0 };
});

const left = computed(() => (t.value.nextDueAt ? t.value.nextDueAt - now.value : 0));
// When the countdown runs out, ask for a fresh snapshot.
watch(
  () => t.value.nextDueAt > 0 && left.value <= 0,
  (due) => {
    if (due) refresh();
  },
);

function onKey(e: KeyboardEvent) {
  if (e.metaKey || e.ctrlKey || e.altKey) return;
  const el = e.target as HTMLElement | null;
  if (el && (el.tagName === "INPUT" || el.tagName === "SELECT")) return;
  if (e.key === "c" || e.key === "C") start("choose");
  else if (e.key === "w" || e.key === "W") start("write");
}
onMounted(() => {
  window.addEventListener("keydown", onKey);
  reportOnce("today", () => {
    const cells = document.querySelectorAll(".today .board .cell").length;
    const cq = CSS.supports("width", "1cqw") && CSS.supports("container-type", "size");
    const mix = CSS.supports("color", "color-mix(in srgb, red 50%, blue)");
    return `today window=${innerWidth}x${innerHeight} board=${box(".today .board")} cells=${cells} side=${box(".today .side")} cq=${cq} colormix=${mix}`;
  });
});
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));

const legend = ["l0", "l1", "l2", "l3", "l4"];
</script>

<template>
  <section class="today">
    <div class="left">
      <div class="stack">
        <header class="head">
          <p class="lit">
            <span class="big num">{{ t.lit }}</span>
            <span class="of">{{ tr(`of ${t.totalCards} lit`, `из ${t.totalCards} горят`) }}</span>
          </p>
          <p class="sub">{{ sub }}</p>
        </header>

        <div class="boardbox">
          <Board interactive :wake="playWake" :topic="hoverTopic || scope" @hover="hover = $event" @pick="pick" />
        </div>

        <ul class="topics scroll">
          <li>
            <button class="tchip" :class="{ on: !scope }" type="button" @click="scope = ''">
              <span class="tn">{{ tr("All topics", "Все темы") }}</span><span class="num">{{ t.lit }}/{{ t.totalCards }}</span>
            </button>
          </li>
          <li v-for="tp in topics" :key="tp.id">
            <button
              class="tchip"
              :class="{ on: scope === tp.id }"
              type="button"
              @mouseenter="hoverTopic = tp.id"
              @mouseleave="hoverTopic = ''"
              @click="scope = scope === tp.id ? '' : tp.id"
            >
              <span class="tn">{{ tp.name }}</span><span class="num">{{ tp.lit }}/{{ (tp.bubbles ?? []).length }}</span>
            </button>
          </li>
        </ul>

        <p class="info">
          <span v-if="hover" class="what"><strong>{{ hover.title }}</strong> <span class="dim">{{ hover.topicName }}, {{ cellWords(hover) }}</span></span>
          <span v-else class="what faint">{{ tr("Each cell is one formula. Click one to open it.", "Каждая клетка — одна формула. Нажми, чтобы открыть.") }}</span>
          <span class="legend" aria-hidden="true">
            <span class="faint">{{ tr("new", "новая") }}</span><i v-for="l in legend" :key="l" class="cell" :class="l" /><span class="faint">{{ tr("solid", "выучена") }}</span>
            <i class="cell trouble gapl" /><span class="faint">{{ tr("needs work", "трудная") }}</span>
          </span>
        </p>
      </div>
    </div>

    <aside class="side scroll">
      <p v-if="snap?.notice" class="notice">{{ snap.notice }}</p>

      <p class="scopeline">
        <span class="faint">{{ tr("Studying", "Учим") }}</span>
        <strong>{{ sel ? sel.name : tr(`all ${t.totalCards} formulas`, `все ${t.totalCards} ${pl(t.totalCards, "", "", "формулу", "формулы", "формул")}`) }}</strong>
        <button v-if="sel" class="link small" type="button" @click="scope = ''">{{ tr("Show all topics", "Все темы") }}</button>
      </p>

      <section class="panel mode">
        <div class="mh">
          <h2>{{ tr("Choose", "Выбор") }}</h2>
          <span class="wait" :class="{ hot: !idle('choose') }">{{ waiting("choose") }}</span>
        </div>
        <p class="dim small">{{ tr("Pick the right formula out of four.", "Выбери верную формулу из четырёх.") }}</p>
        <div class="row">
          <button class="btn" type="button" :disabled="!counts.choose.total" @click="start('choose')">
            {{ idle("choose") ? tr("Choose ahead", "Повторить заранее") : tr("Choose now", "Выбирать") }} <span class="kbd">C</span>
          </button>
          <button class="btn quiet" type="button" :disabled="!counts.choose.total" @click="startAll('choose')">{{ tr("All", "Все") }} {{ counts.choose.total }}</button>
        </div>
      </section>

      <section class="panel mode">
        <div class="mh">
          <h2>{{ tr("Write", "Письмо") }}</h2>
          <span class="wait" :class="{ hot: !idle('write') }">{{ counts.write.total ? waiting("write") : tr("none to write here", "здесь нечего писать") }}</span>
        </div>
        <p class="dim small">{{ tr("Type the formula yourself, like 4/3pir^3.", "Напиши формулу сам, например 4/3pir^3.") }}</p>
        <div class="row">
          <button class="btn" type="button" :disabled="!counts.write.total" @click="start('write')">
            {{ idle("write") ? tr("Write ahead", "Написать заранее") : tr("Write now", "Писать") }} <span class="kbd">W</span>
          </button>
          <button class="btn quiet" type="button" :disabled="!counts.write.total" @click="startAll('write')">{{ tr("All", "Все") }} {{ counts.write.total }}</button>
        </div>
      </section>

      <section class="panel day" :aria-label="tr('Today', 'Сегодня')">
        <div><span class="n num">{{ today.answered }}</span><span class="l">{{ tr("answered today", "ответов сегодня") }}</span></div>
        <div><span class="n num">{{ today.answered ? `${today.right}%` : "–" }}</span><span class="l">{{ tr("right", "верно") }}</span></div>
        <div><span class="n num">{{ t.streak }}</span><span class="l">{{ pl(t.streak, "day", "days", "день", "дня", "дней") }} {{ tr("in a row", "подряд") }}</span></div>
      </section>

      <section class="panel"><ReminderControls compact /></section>

      <p v-if="t.nextDueAt && left > 0" class="nextline faint small num">{{ tr("Next one comes back in", "Следующая вернётся через") }} {{ countdown(left, lang) }}</p>
    </aside>
  </section>
</template>

<style scoped>
.today {
  height: 100%;
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(300px, 31vw, 420px);
  gap: var(--pad);
  padding: var(--gap) var(--pad) var(--pad);
}

/* The left side: headline, the board, the topics, a line about the cell
   under the pointer. Narrow: stacked, topics in one scrolling row. Wide:
   the topics become a list beside the board. */
.left { min-width: 0; min-height: 0; container-type: size; }
.stack { height: 100%; display: grid; grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr) auto auto; gap: 14px; }
.lit { display: flex; align-items: baseline; gap: 14px; }
.big { font-size: clamp(60px, 7.2vw, 112px); line-height: 0.86; font-weight: 800; font-stretch: 78%; color: var(--amber); }
.of { font-size: clamp(18px, 1.7vw, 28px); font-weight: 600; }
.sub { margin-top: 10px; color: var(--text-2); font-size: clamp(14px, 1.1vw, 17px); }
.boardbox { min-height: 0; --place: start; }
.boardbox :deep(.fit) { place-items: start; }

.topics { display: flex; flex-wrap: wrap; gap: 6px; }
.tchip {
  height: 32px;
  padding: 0 10px;
  border: none;
  border-radius: 8px;
  background: var(--panel);
  color: var(--text-2);
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  cursor: pointer;
  white-space: nowrap;
  text-align: left;
  transition: color 120ms var(--ease), background-color 120ms var(--ease);
}
.tchip:hover { color: var(--text); background: var(--panel-2); }
.tchip .num { color: var(--text-3); font-size: 12px; }
.tchip.on { color: var(--text); background: var(--panel-2); box-shadow: inset 0 0 0 1.5px var(--amber); }

.info { min-height: 22px; display: flex; align-items: center; justify-content: space-between; gap: 16px; font-size: 13px; }
.what { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.legend { display: inline-flex; align-items: center; gap: 4px; flex: none; }
.legend .cell { width: 11px; --glow: 4px; }
.legend .faint { margin: 0 4px; }
.legend .gapl { margin-left: 10px; }

@container (min-width: 620px) {
  .stack { grid-template-columns: minmax(0, 1fr) minmax(190px, 240px); grid-template-rows: auto minmax(0, 1fr) auto; column-gap: var(--gap); }
  .head, .info { grid-column: 1 / -1; }
  .topics { flex-direction: column; flex-wrap: nowrap; overflow-y: auto; align-self: start; max-height: 100%; }
  .tchip { width: 100%; white-space: normal; height: auto; min-height: 34px; padding: 6px 10px; line-height: 1.25; }
}

/* The right side: what to do. */
.side { min-height: 0; display: flex; flex-direction: column; gap: 12px; }
.notice { color: var(--bad); font-size: 13px; }
.scopeline { display: flex; align-items: baseline; gap: 8px; flex-wrap: wrap; font-size: 15px; padding: 2px 2px 0; }
.scopeline .link { margin-left: auto; }
.mode { display: flex; flex-direction: column; gap: 6px; }
.mh { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.mh h2 { font-size: 22px; font-weight: 800; font-stretch: 105%; }
.wait { font-size: 13px; color: var(--text-3); font-variant-numeric: tabular-nums; }
.wait.hot { color: var(--amber); font-weight: 600; }
.row { display: flex; gap: 8px; margin-top: 10px; }
.row .btn { flex: 1; }
.row .btn.quiet { flex: 0 0 auto; }
.day { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }
.day > div { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.day .n { font-size: 26px; font-weight: 800; font-stretch: 85%; line-height: 1.1; }
.day .l { font-size: 12px; color: var(--text-3); }
.nextline { padding: 0 2px; }
</style>
