<script setup lang="ts">
// "Write the formula": a field for plain text such as 4/3pir^3, a live
// preview set in KaTeX, and the check. A typo in the syntax or a letter
// that is not in the formula is pointed out without counting as an answer;
// only a formula that reads but gives other values counts as wrong.
import { computed, nextTick, onMounted, ref, watch } from "vue";
import katex from "katex";
import { check, parse, toTex } from "../../scripts/expr.mjs";
import { api, type Feedback, type ItemView } from "../api";
import { run } from "../store";
import Rich from "./Rich.vue";
import { tr } from "../i18n";

const props = defineProps<{ item: ItemView; fb: Feedback | null }>();

const text = ref("");
const hint = ref("");
const busy = ref(false);
const input = ref<HTMLInputElement | null>(null);

const vars = computed(() => (props.item.vars ?? []).map((v) => (v === "theta" ? "θ" : v)));
const tex = (s: string) => katex.renderToString(s, { throwOnError: false });
const usesHtml = computed(() => vars.value.map((v) => tex(v === "θ" ? "\\theta" : v)));
const usesLine = computed(() => {
  const h = usesHtml.value;
  const list = h.length === 1 ? h[0] : `${h.slice(0, -1).join(", ")} and ${h[h.length - 1]}`;
  return `${tr("Use", "Используй")} ${list.replace(/ and /, tr(" and ", " и "))}.`;
});

const preview = computed(() => {
  const t = (props.fb ? props.fb.written : text.value).trim();
  if (!t) return "";
  try {
    return tex(toTex(parse(t)));
  } catch {
    return "";
  }
});

async function focus() {
  await nextTick();
  input.value?.focus();
}
onMounted(focus);
watch(
  () => props.item.key,
  () => {
    text.value = "";
    hint.value = "";
    focus();
  },
);
watch(text, () => (hint.value = ""));
watch(
  () => props.fb,
  (f) => {
    if (f) text.value = f.written;
  },
  { immediate: true },
);

async function submit() {
  if (busy.value || props.fb) return;
  const t = text.value.trim();
  if (!t) {
    hint.value = tr("Write the formula, or press I don't know.", "Напиши формулу или нажми «Не знаю».");
    return;
  }
  const res = check(t, props.item.expect);
  if (!res.ok && res.reason !== "value") {
    hint.value = tr(res.message, ruMessage(res.message));
    return;
  }
  busy.value = true;
  await run(api.AnswerWritten(t, res.ok));
  busy.value = false;
}

/** The checker's messages in Russian. */
function ruMessage(m: string): string {
  const extra = /^There is no (.+) in this formula\.$/.exec(m);
  if (extra) return `В этой формуле нет ${extra[1].replace(/, /g, ", ")}.`;
  const bad = /^I cannot read "(.+)"\.$/.exec(m);
  if (bad) return `Не могу прочитать «${bad[1]}».`;
  return (
    {
      "The formula ends too early.": "Формула обрывается.",
      "A bracket is not closed.": "Скобка не закрыта.",
      "There is a closing bracket too many.": "Лишняя закрывающая скобка.",
      "Part of the formula is left over.": "Часть формулы лишняя.",
      "Write a formula first.": "Сначала напиши формулу.",
      "This card cannot be checked.": "Эту карточку нельзя проверить.",
    }[m] ?? "Не могу прочитать формулу."
  );
}

async function giveUp() {
  if (busy.value || props.fb) return;
  busy.value = true;
  await run(api.AnswerWritten("", false));
  busy.value = false;
}
</script>

<template>
  <div class="write" :class="{ done: !!fb, 'is-right': fb?.correct, 'is-wrong': fb && !fb.correct }">
    <div class="line">
      <input
        ref="input"
        v-model="text"
        class="entry"
        :disabled="!!fb"
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        :placeholder="tr('Type the formula', 'Напиши формулу')"
        :aria-label="tr('Your formula', 'Твоя формула')"
        @keydown.enter.prevent="submit"
      />
      <button v-if="!fb" class="btn" type="button" :disabled="busy" @click="submit">{{ tr("Check", "Проверить") }} <span class="kbd">↵</span></button>
    </div>

    <p class="uses">
      <Rich v-if="vars.length" class="v" :html="usesLine" />
      <span v-else>{{ tr("The answer is a number.", "Ответ — число.") }}</span>
      <span v-if="vars.includes('θ')" class="theta">{{ tr("Type θ as", "θ пиши словом") }} <code>theta</code></span>
      <span class="faint">{{ tr("Type it like 1/2bh, sqrt(a^2+b^2) or 2pir. π, θ, √ and ² work too.", "Пиши так: 1/2bh, sqrt(a^2+b^2) или 2pir. Можно π, θ, √ и ².") }}</span>
    </p>

    <div class="preview" aria-live="polite">
      <Rich v-if="preview" class="tex" :html="preview" />
      <span v-else-if="!fb" class="faint">{{ tr("Your formula appears here as you type.", "Здесь появится формула, пока ты пишешь.") }}</span>
      <span v-else class="faint">{{ tr("No answer.", "Нет ответа.") }}</span>
    </div>
    <p v-if="hint" class="hint">{{ hint }}</p>
    <button v-if="!fb" class="link idk" type="button" @click="giveUp">{{ tr("I don't know, show it", "Не знаю, покажи") }}</button>

    <div v-if="fb" class="answer">
      <span class="lbl">{{ tr("The formula", "Формула") }}</span>
      <Rich class="tex" :html="fb.answer" />
    </div>
  </div>
</template>

<style scoped>
.write { display: flex; flex-direction: column; gap: 14px; }
.line { display: flex; gap: 12px; align-items: stretch; }
.entry {
  flex: 1;
  min-width: 0;
  height: clamp(56px, 8vh, 72px);
  font-size: clamp(22px, 2.2vw, 30px);
  font-weight: 500;
  padding: 0 18px;
  border: none;
  border-radius: 14px;
  background: var(--panel);
  box-shadow: inset 0 0 0 1.5px var(--line-2);
  color: var(--text);
  letter-spacing: 0.01em;
}
.entry::placeholder { color: var(--text-3); }
.entry:focus-visible { outline: none; box-shadow: inset 0 0 0 2px var(--amber); }
.entry:disabled { opacity: 1; -webkit-text-fill-color: var(--text); }
.is-right .entry { box-shadow: inset 0 0 0 2px var(--good); background: color-mix(in srgb, var(--good) 10%, var(--panel)); }
.is-wrong .entry { box-shadow: inset 0 0 0 2px var(--bad); background: color-mix(in srgb, var(--bad) 9%, var(--panel)); }
.line .btn { height: auto; min-width: 128px; border-radius: 14px; }
.uses { font-size: 15px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 2px 12px; }
.uses .v :deep(.katex) { font-size: 1.2em; color: var(--amber); }
.uses .faint { font-size: 13px; }
.theta code { padding: 2px 8px; border-radius: 6px; background: var(--panel); color: var(--amber); font: inherit; font-weight: 600; }
.preview { min-height: clamp(56px, 9vh, 88px); display: flex; align-items: center; padding: 0 4px; }
.tex :deep(.katex) { font-size: var(--fs-math); }
.hint { color: var(--bad); font-size: 14px; }
.idk { align-self: flex-start; }
.answer {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 14px 18px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--good) 10%, var(--panel));
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--good) 55%, transparent);
}
.answer .lbl { font-size: 13px; color: var(--good); font-weight: 600; flex: none; }
</style>
