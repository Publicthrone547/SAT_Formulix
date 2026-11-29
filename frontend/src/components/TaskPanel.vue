<script setup lang="ts">
// The practice tasks of a formula, beside the question: one task at a time,
// with its figure, answered by choosing or typing. Nothing here is graded
// into the schedule. The text is the bank's, in English.
import { computed, ref, watch } from "vue";
import { api, type Task } from "../api";
import { tr } from "../i18n";
import { marks, places } from "../taskstate";
import { matches, readNumber, shownAnswer } from "../taskcheck";
import Rich from "./Rich.vue";

const props = defineProps<{ card: string }>();
defineEmits<{ close: [] }>();

const tasks = ref<Task[]>([]);
const loading = ref(true);
const at = ref(0);
const typed = ref("");
const hint = ref("");
const scroller = ref<HTMLElement | null>(null);

watch(
  () => props.card,
  async (card) => {
    loading.value = true;
    tasks.value = [];
    let list: Task[] = [];
    try {
      list = (await api.Tasks(card)) ?? [];
    } catch {
      list = [];
    }
    if (card !== props.card) return; // another formula came up meanwhile
    tasks.value = list;
    at.value = Math.min(places.get(card) ?? 0, Math.max(0, list.length - 1));
    loading.value = false;
  },
  { immediate: true },
);

const task = computed(() => tasks.value[at.value] ?? null);
const mark = computed(() => (task.value ? marks.get(task.value.id) : undefined));
const choices = computed(() => task.value?.choices ?? []);
const answerText = computed(() => (task.value?.answers ?? []).map(shownAnswer).join(tr(" or ", " или ")));

watch(task, () => {
  typed.value = mark.value?.typed ?? "";
  hint.value = "";
  if (scroller.value) scroller.value.scrollTop = 0;
});

function go(delta: number) {
  const to = at.value + delta;
  if (to < 0 || to >= tasks.value.length) return;
  at.value = to;
  places.set(props.card, to);
}

function pick(id: string) {
  const t = task.value;
  if (!t || mark.value) return;
  marks.set(t.id, { picked: id, typed: "", right: id === t.right });
}

function checkTyped() {
  const t = task.value;
  if (!t || mark.value) return;
  if (readNumber(typed.value) === null) {
    hint.value = tr("Type a number, such as 12, 0.75 or 3/4.", "Введи число: 12, 0.75 или 3/4.");
    return;
  }
  marks.set(t.id, { picked: "", typed: typed.value, right: matches(typed.value, t.answers ?? []) });
}

function show() {
  if (task.value && !mark.value) marks.set(task.value.id, { picked: "", typed: typed.value, right: null });
}

function again() {
  if (!task.value) return;
  marks.delete(task.value.id);
  typed.value = "";
}

function stateOf(id: string): string {
  const m = mark.value;
  if (!m) return "";
  if (id === task.value?.right) return "right";
  return id === m.picked ? "wrong" : "faded";
}
</script>

<template>
  <aside class="panel-tasks" :aria-label="tr('Tasks with this formula', 'Задачи с этой формулой')">
    <header>
      <strong>{{ tr("Tasks", "Задачи") }}</strong>
      <span class="grow" />
      <template v-if="tasks.length">
        <button class="ic" type="button" :disabled="at === 0" :aria-label="tr('Previous task', 'Предыдущая задача')" @click="go(-1)">
          <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M12.5 4.5L7 10l5.5 5.5" /></svg>
        </button>
        <span class="num pos">{{ at + 1 }} / {{ tasks.length }}</span>
        <button class="ic" type="button" :disabled="at === tasks.length - 1" :aria-label="tr('Next task', 'Следующая задача')" @click="go(1)">
          <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M7.5 4.5L13 10l-5.5 5.5" /></svg>
        </button>
      </template>
      <button class="ic shut" type="button" :aria-label="tr('Close', 'Закрыть')" :title="tr('Close (T)', 'Закрыть (T)')" @click="$emit('close')">
        <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M5 5l10 10M15 5L5 15" /></svg>
      </button>
    </header>

    <div ref="scroller" class="in scroll">
      <p v-if="!loading && !task" class="dim">{{ tr("There are no tasks for this formula.", "Для этой формулы задач нет.") }}</p>
      <div v-else-if="task" :key="task.id">
        <Rich tag="div" class="text" :html="task.html" />

        <ol v-if="choices.length" class="choices">
          <li v-for="c in choices" :key="c.id">
            <button type="button" class="choice" :class="stateOf(c.id)" :disabled="!!mark" @click="pick(c.id)">
              <span class="letter">{{ c.id }}</span>
              <Rich class="text" :html="c.html" />
            </button>
          </li>
        </ol>
        <form v-else class="typed" @submit.prevent="checkTyped">
          <input
            v-model="typed"
            class="field"
            :class="{ right: mark?.right, wrong: mark?.right === false }"
            :disabled="!!mark"
            autocomplete="off"
            spellcheck="false"
            :placeholder="tr('Your answer', 'Твой ответ')"
            :aria-label="tr('Your answer', 'Твой ответ')"
          />
          <button class="btn quiet sm" type="submit" :disabled="!!mark">{{ tr("Check", "Проверить") }}</button>
        </form>
        <p v-if="hint && !mark" class="no">{{ hint }}</p>

        <p class="result" aria-live="polite">
          <template v-if="mark">
            <strong v-if="mark.right" class="ok">{{ tr("Correct.", "Верно.") }}</strong>
            <strong v-else-if="mark.right === false" class="no">{{ tr("Not quite.", "Не совсем.") }}</strong>
            <span v-if="!mark.right">{{ tr("Answer:", "Ответ:") }} <b>{{ choices.length ? task.right : answerText }}</b></span>
            <button class="link" type="button" @click="again">{{ tr("Try again", "Ещё раз") }}</button>
          </template>
          <button v-else class="link" type="button" @click="show">{{ tr("Show the answer", "Показать ответ") }}</button>
        </p>
        <p class="faint src">{{ task.source }}</p>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.panel-tasks { display: flex; flex-direction: column; min-height: 0; background: var(--panel); border-left: 1px solid var(--line); }
header { flex: none; display: flex; align-items: center; gap: 6px; padding: 12px 12px 12px 20px; border-bottom: 1px solid var(--line); }
.grow { flex: 1; }
.pos { color: var(--text-2); font-weight: 600; min-width: 3.6em; text-align: center; }
.ic { width: 32px; height: 32px; flex: none; display: grid; place-items: center; padding: 0; border: none; border-radius: 8px; background: none; color: var(--text-2); cursor: pointer; }
.ic:not(:disabled):hover { background: var(--panel-2); color: var(--text); }
.ic:disabled { opacity: 0.3; cursor: default; }
.ic svg { width: 18px; height: 18px; fill: none; stroke: currentColor; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
.shut { margin-left: 8px; }
.in { flex: 1; min-height: 0; padding: 18px 20px 20px; user-select: text; }

.text { font-size: 16px; line-height: 1.55; overflow-wrap: anywhere; }
.text :deep(p + p), .text :deep(p + img), .text :deep(p + table), .text :deep(img + p), .text :deep(table + p) { margin-top: 10px; }
.text :deep(.mid) { text-align: center; }
.text :deep(img) { display: block; max-width: 100%; height: auto; max-height: 300px; object-fit: contain; margin: 0 auto; padding: 10px; border-radius: 10px; background: #fff; }
.text :deep(table) { width: 100%; border-collapse: collapse; font-size: 14px; }
.text :deep(th), .text :deep(td) { padding: 6px 8px; border: 1px solid var(--line-2); text-align: center; font-weight: 400; }
.text :deep(th) { color: var(--text-2); font-weight: 600; }
.text :deep(.katex) { font-size: 1.08em; }

.choices { display: grid; gap: 8px; margin-top: 16px; }
.choice { width: 100%; min-height: 44px; display: flex; align-items: center; gap: 12px; padding: 8px 12px; border: none; border-radius: 10px; background: var(--panel-2); box-shadow: inset 0 0 0 1px var(--line); text-align: left; cursor: pointer; user-select: none; }
.choice:disabled { cursor: default; }
.choice:not(:disabled):hover { box-shadow: inset 0 0 0 1px var(--line-2); background: #232A35; }
.letter { flex: none; width: 24px; height: 24px; display: grid; place-items: center; border-radius: 50%; box-shadow: inset 0 0 0 1px var(--line-2); color: var(--text-2); font-size: 12px; font-weight: 700; }
.choice.right { background: color-mix(in srgb, var(--good) 12%, var(--panel)); box-shadow: inset 0 0 0 1.5px var(--good); }
.choice.right .letter { background: var(--good); color: #06240F; box-shadow: none; }
.choice.wrong { background: color-mix(in srgb, var(--bad) 10%, var(--panel)); box-shadow: inset 0 0 0 1.5px var(--bad); }
.choice.wrong .letter { background: var(--bad); color: #2A0905; box-shadow: none; }
.choice.faded { opacity: 0.45; }

.typed { display: flex; gap: 8px; margin-top: 16px; }
.typed .field { flex: 1; min-width: 0; height: 44px; font-size: 17px; }
.typed .btn { height: 44px; font-size: 14px; }
.field.right { box-shadow: inset 0 0 0 1.5px var(--good); }
.field.wrong { box-shadow: inset 0 0 0 1.5px var(--bad); }
.result { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; margin-top: 14px; min-height: 28px; }
.ok { color: var(--good); }
.no { color: var(--bad); }
.no:not(strong) { margin-top: 8px; font-size: 14px; }
.src { margin-top: 14px; font-size: 12px; user-select: none; }
</style>
