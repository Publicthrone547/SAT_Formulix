<script setup lang="ts">
// All formulas: every card and note, grouped by topic, searchable, with
// rescheduling, setting aside and starting over.
import { computed, onMounted, ref, shallowRef, watch } from "vue";
import { api, errMsg, type Chip, type LibraryItem } from "../api";
import { error, run, snap } from "../store";
import { dueText, otherMinutes } from "../format";
import { useNow } from "../clock";
import Bubble from "../components/Bubble.vue";
import Rich from "../components/Rich.vue";
import RepeatBar from "../components/RepeatBar.vue";

const items = shallowRef<LibraryItem[]>([]);
const search = ref("");
const filter = ref<"all" | "due" | "trouble" | "aside">("all");
const open = ref("");
const chipSel = ref(-1);
const otherValue = ref("2");
const otherUnit = ref<"minutes" | "hours" | "days">("days");
const now = useNow();

async function load() {
  try {
    items.value = (await api.Library()) ?? [];
  } catch (e) {
    error.value = errMsg(e);
  }
}
onMounted(load);

const chips: Chip[] = [
  { label: "1 day", minutes: 1440 },
  { label: "3 days", minutes: 4320 },
  { label: "1 week", minutes: 10080 },
  { label: "1 month", minutes: 43200 },
  { label: "Other", minutes: -1 },
];

const filters = [
  { id: "all", label: "All" },
  { id: "due", label: "Due" },
  { id: "trouble", label: "Trouble" },
  { id: "aside", label: "Set aside" },
] as const;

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
    .map((t) => ({ id: t.id, name: t.name, items: items.value.filter((it) => it.topic === t.id && pass(it)) }))
    .filter((g) => g.items.length);
});
const shown = computed(() => groups.value.reduce((n, g) => n + g.items.length, 0));

const marks: Record<string, string> = { new: "empty", learning: "half", known: "filled", trouble: "struck", aside: "aside" };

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
      <input v-model="search" class="field search" type="search" placeholder="Search formulas" aria-label="Search formulas" />
      <div class="chips" role="radiogroup" aria-label="Show">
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
    </div>

    <p v-if="!shown" class="soft empty">No formulas match. Clear the search or choose All.</p>

    <section v-for="g in groups" :key="g.id" class="group">
      <h2 class="gname">{{ g.name }}</h2>
      <ul class="rows">
        <li v-for="it in g.items" :key="it.id" :class="{ isopen: open === it.id }">
          <button class="row" type="button" :aria-expanded="open === it.id" @click="toggle(it.id)">
            <template v-if="it.kind === 'card'">
              <Bubble small :mark="marks[it.status] ?? 'empty'" />
              <span class="title">{{ it.title }}</span>
              <Rich class="ans" :html="it.a" />
              <span class="label meta">{{ it.tier === "A" ? "Very common" : "Less common" }}</span>
              <span class="label meta when">{{ it.status === "aside" ? "set aside" : dueText(it.dueAt, now) }}</span>
            </template>
            <template v-else>
              <span class="notemark label">Note</span>
              <span class="title">{{ it.title }}</span>
              <span />
              <span />
              <span class="label meta when">{{ it.read ? "read" : "not read yet" }}</span>
            </template>
          </button>

          <div v-if="open === it.id" class="detail">
            <template v-if="it.kind === 'card'">
              <Rich tag="p" class="dq" :html="it.q" />
              <Rich tag="p" class="da" :html="it.a" />
              <Rich v-if="it.why" tag="p" class="dw" :html="it.why" />
              <p v-if="it.sheet" class="label soft">On the reference sheet</p>
              <RepeatBar
                v-model:value="otherValue"
                v-model:unit="otherUnit"
                label="Repeat in"
                :chips="chips"
                :selected="chipSel"
                @select="(i) => choose(it.id, i)"
                @submit="submitOther(it.id)"
              />
              <div class="acts">
                <button v-if="it.status === 'aside'" class="link" type="button" @click="after(api.SetAside(it.id, false))">Bring back</button>
                <button v-else class="link" type="button" @click="after(api.SetAside(it.id, true))">Set aside</button>
                <button v-if="it.status !== 'new' || it.dueAt" class="link danger" type="button" @click="after(api.ResetCard(it.id))">Start over</button>
              </div>
            </template>
            <Rich v-else tag="p" class="dw" :html="it.a" />
          </div>
        </li>
      </ul>
    </section>
  </section>
</template>

<style scoped>
.tools { display: flex; flex-wrap: wrap; gap: 14px 24px; align-items: center; margin-bottom: 22px; }
.search { flex: 1; min-width: 220px; height: 36px; font-size: 16px; }
.search::placeholder { color: var(--graphite-soft); }
.chips { display: flex; gap: 6px; }
.empty { margin: 10px 0; }
.group { margin-bottom: 26px; }
.gname { font-size: 16px; font-weight: 600; margin: 0 0 6px; }
.rows { list-style: none; margin: 0; padding: 0; border-top: 1px solid var(--form-rule); }
.rows > li { border-bottom: 1px solid var(--form-rule); }
.rows > li.isopen { background: var(--form-tint); }
.row {
  width: 100%;
  display: grid;
  grid-template-columns: 24px minmax(0, 1.3fr) minmax(0, 1fr) 84px 76px;
  align-items: center;
  gap: 12px;
  padding: 9px 6px;
  min-height: 44px;
  background: none;
  border: none;
  text-align: left;
  cursor: pointer;
}
.row:hover { background: var(--form-tint); }
.row:focus-visible { outline-offset: -2px; }
.title { font-size: 15px; line-height: 1.3; }
.ans { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.meta { color: var(--graphite-soft); }
.when { text-align: right; }
.notemark { font-size: 11px; }
.detail { padding: 4px 36px 18px; display: flex; flex-direction: column; gap: 10px; }
.detail p { margin: 0; }
.dq { font-weight: 600; font-size: 17px; }
.da :deep(.katex) { font-size: 22px; }
.dw { max-width: 62ch; line-height: 1.55; }
.acts { display: flex; gap: 22px; }
</style>
