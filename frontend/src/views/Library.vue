<script setup lang="ts">
// Formulas: every card and note, grouped by topic, searchable, with
// rescheduling, setting aside and starting over.
import { computed, nextTick, onMounted, ref, shallowRef, watch } from "vue";
import { api, errMsg, type Chip, type LibraryItem } from "../api";
import { error, focusCard, run, snap } from "../store";
import { dueText, otherMinutes } from "../format";
import { useNow } from "../clock";
import { cellClass, cells, cellWords } from "../board";
import Rich from "../components/Rich.vue";
import RepeatBar from "../components/RepeatBar.vue";
import { lang, pl, tr } from "../i18n";

const items = shallowRef<LibraryItem[]>([]);
const search = ref("");
const filter = ref<"all" | "due" | "trouble" | "aside">("all");
const open = ref("");
const chipSel = ref(-1);
const otherValue = ref("2");
const otherUnit = ref<"minutes" | "hours" | "days">("days");
const now = useNow();
const list = ref<HTMLElement | null>(null);

async function load() {
  try {
    items.value = (await api.Library()) ?? [];
  } catch (e) {
    error.value = errMsg(e);
  }
}

// A click on a cell of the board lands here with that card open.
async function showFocused() {
  const id = focusCard.value;
  if (!id) return;
  focusCard.value = "";
  search.value = "";
  filter.value = "all";
  await nextTick();
  open.value = id;
  await nextTick();
  list.value?.querySelector(`[data-id="${id}"]`)?.scrollIntoView({ block: "center" });
}
onMounted(async () => {
  await load();
  showFocused();
});

const chips: Chip[] = [
  { label: "1 day", minutes: 1440 },
  { label: "3 days", minutes: 4320 },
  { label: "1 week", minutes: 10080 },
  { label: "1 month", minutes: 43200 },
  { label: "Other", minutes: -1 },
];

const filters = computed(() => [
  { id: "all" as const, label: tr("All", "Все") },
  { id: "due" as const, label: tr("Due", "Пора") },
  { id: "trouble" as const, label: tr("Needs work", "Трудные") },
  { id: "aside" as const, label: tr("Set aside", "Отложенные") },
]);

const byId = computed(() => new Map(cells.value.map((c) => [c.id, c])));
const light = (it: LibraryItem) => byId.value.get(it.id) ?? { status: it.status, level: 0 };

const groups = computed(() => {
  const q = search.value.trim().toLowerCase();
  const pass = (it: LibraryItem) => {
    if (q && !`${it.title} ${it.qText}`.toLowerCase().includes(q)) return false;
    switch (filter.value) {
      case "due":
        return it.kind === "card" && it.status !== "aside" && it.dueAt > 0 && it.dueAt <= now.value;
      case "trouble":
        return it.status === "trouble";
      case "aside":
        return it.status === "aside";
    }
    return true;
  };
  const topics = snap.value?.today.topics ?? [];
  return topics
    .map((t) => ({ id: t.id, name: t.name, lit: t.lit, total: (t.bubbles ?? []).length, items: items.value.filter((it) => it.topic === t.id && pass(it)) }))
    .filter((g) => g.items.length);
});
const shown = computed(() => groups.value.reduce((n, g) => n + g.items.filter((i) => i.kind === "card").length, 0));

function toggle(id: string) {
  open.value = open.value === id ? "" : id;
  chipSel.value = -1;
}

async function after(p: Promise<unknown>) {
  await run(p as never);
  await load();
}

function choose(id: string, i: number) {
  chipSel.value = i;
  if (chips[i].minutes !== -1) after(api.Reschedule(id, chips[i].minutes));
}
function submitOther(id: string) {
  const m = otherMinutes(otherValue.value, otherUnit.value);
  if (m) after(api.Reschedule(id, m));
}

watch([search, filter], () => (open.value = ""));
</script>

<template>
  <section class="lib">
    <div class="tools">
      <input v-model="search" class="field search" type="search" :placeholder="tr('Search formulas', 'Поиск формул')" :aria-label="tr('Search formulas', 'Поиск формул')" />
      <div class="chips" role="radiogroup" :aria-label="tr('Show', 'Показать')">
        <button
          v-for="f in filters"
          :key="f.id"
          type="button"
          role="radio"
          class="chip"
          :class="{ on: filter === f.id }"
          :aria-checked="filter === f.id"
          @click="filter = f.id"
        >
          {{ f.label }}
        </button>
      </div>
      <span class="faint small num count">{{ shown }} {{ pl(shown, "formula", "formulas", "формула", "формулы", "формул") }}</span>
    </div>

    <div ref="list" class="list scroll">
      <p v-if="!groups.length" class="dim empty">{{ tr("No formulas match. Clear the search or choose All.", "Ничего не найдено. Очисти поиск или выбери «Все».") }}</p>

      <section v-for="g in groups" :key="g.id" class="group">
        <h2 class="gname">{{ g.name }} <span class="faint num">{{ g.lit }}/{{ g.total }} {{ tr("lit", "горят") }}</span></h2>
        <ul class="rows">
          <li v-for="it in g.items" :key="it.id" :data-id="it.id" :class="{ isopen: open === it.id }">
            <button class="row" type="button" :aria-expanded="open === it.id" @click="toggle(it.id)">
              <template v-if="it.kind === 'card'">
                <span class="cell" :class="cellClass(light(it))" :title="cellWords(light(it))" />
                <span class="title">{{ it.title }}</span>
                <Rich class="ans" :html="it.a" />
                <span class="meta">{{ it.tier === "A" ? tr("Very common", "Часто") : tr("Less common", "Реже") }}</span>
                <span class="meta when num" :class="{ due: it.dueAt > 0 && it.dueAt <= now && it.status !== 'aside' }">
                  {{ it.status === "aside" ? tr("set aside", "отложена") : dueText(it.dueAt, now, lang) }}
                </span>
              </template>
              <template v-else>
                <span class="notemark">{{ tr("Note", "Заметка") }}</span>
                <span class="title">{{ it.title }}</span>
                <span />
                <span />
                <span class="meta when">{{ it.read ? tr("read", "прочитана") : tr("not read yet", "не прочитана") }}</span>
              </template>
            </button>

            <div v-if="open === it.id" class="detail">
              <template v-if="it.kind === 'card'">
                <Rich tag="p" class="dq" :html="it.q" />
                <Rich tag="p" class="da" :html="it.a" />
                <Rich v-if="it.why" tag="p" class="dw" :html="it.why" />
                <p class="dim small">{{ cellWords(light(it)) }}<template v-if="it.sheet">{{ tr(", on the reference sheet", ", есть в справочном листе") }}</template></p>
                <RepeatBar
                  v-model:value="otherValue"
                  v-model:unit="otherUnit"
                  :label="tr('Repeat in', 'Повторить через')"
                  :chips="chips"
                  :selected="chipSel"
                  @select="(i) => choose(it.id, i)"
                  @submit="submitOther(it.id)"
                />
                <div class="acts">
                  <button v-if="it.status === 'aside'" class="btn quiet sm" type="button" @click="after(api.SetAside(it.id, false))">{{ tr("Bring back", "Вернуть") }}</button>
                  <button v-else class="btn quiet sm" type="button" @click="after(api.SetAside(it.id, true))">{{ tr("Set aside", "Отложить") }}</button>
                  <button v-if="it.status !== 'new' || it.dueAt" class="link danger small" type="button" @click="after(api.ResetCard(it.id))">{{ tr("Start over", "Начать заново") }}</button>
                </div>
              </template>
              <Rich v-else tag="p" class="dw" :html="it.a" />
            </div>
          </li>
        </ul>
      </section>
    </div>
  </section>
</template>

<style scoped>
.lib { height: 100%; display: flex; flex-direction: column; }
.tools { flex: none; display: flex; flex-wrap: wrap; gap: 12px 20px; align-items: center; padding: var(--gap) var(--pad) 14px; }
.search { flex: 1; min-width: 220px; max-width: 520px; height: 40px; font-size: 15px; }
.count { margin-left: auto; }
.list { flex: 1; min-height: 0; padding: 0 var(--pad) var(--pad); }
.empty { padding: 20px 0; }
.group { margin-bottom: 28px; }
.gname { font-size: 15px; font-weight: 700; padding: 8px 0; position: sticky; top: 0; background: var(--bg); z-index: 1; display: flex; gap: 12px; align-items: baseline; }
.gname .faint { font-size: 12px; font-weight: 500; }
.rows > li { border-radius: 10px; }
.rows > li + li { margin-top: 2px; }
.rows > li.isopen { background: var(--panel); }
.row {
  width: 100%;
  display: grid;
  grid-template-columns: 16px minmax(0, 1.3fr) minmax(0, 1fr) 96px 92px;
  align-items: center;
  gap: 14px;
  padding: 8px 12px;
  min-height: 46px;
  background: none;
  border: none;
  border-radius: 10px;
  text-align: left;
  cursor: pointer;
}
.row:hover { background: var(--panel); }
.row .cell { width: 14px; --glow: 5px; }
.title { font-size: 15px; line-height: 1.3; }
.ans { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; color: var(--text-2); }
.ans :deep(.katex) { font-size: 1.05em; }
.meta { color: var(--text-3); font-size: 12px; }
.when { text-align: right; }
.when.due { color: var(--amber); font-weight: 600; }
.notemark { font-size: 10px; color: var(--text-3); font-weight: 600; }
.detail { padding: 6px 42px 18px; display: flex; flex-direction: column; gap: 12px; }
.dq { font-weight: 600; font-size: 17px; }
.da :deep(.katex) { font-size: 26px; }
.dw { max-width: 70ch; line-height: 1.55; color: var(--text-2); }
.acts { display: flex; gap: 18px; align-items: center; }
</style>
