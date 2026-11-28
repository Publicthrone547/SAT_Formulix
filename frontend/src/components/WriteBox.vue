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
  return `Use ${list}.`;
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
    hint.value = "Write the formula, or press I don't know.";
    return;
  }
  const res = check(t, props.item.expect);
  if (!res.ok && res.reason !== "value") {
    hint.value = res.message;
    return;
  }
  busy.value = true;
  await run(api.AnswerWritten(t, res.ok));
  busy.value = false;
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
    <p class="uses">
      <Rich v-if="vars.length" class="v" :html="usesLine" />
      <span v-else>The answer is a number.</span>
      <span class="soft">Type it like 1/2bh, sqrt(a^2+b^2) or 2pir; π, θ, √, ² work too.</span>
    </p>

    <div class="line">
      <input
        ref="input"
        v-model="text"
        class="entry"
        :disabled="!!fb"
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        placeholder="Type the formula"
        aria-label="Your formula"
        @keydown.enter.prevent="submit"
      />
      <button v-if="!fb" class="btn" type="button" :disabled="busy" @click="submit">Check</button>
    </div>

    <div class="preview" aria-live="polite">
      <Rich v-if="preview" class="tex" :html="preview" />
      <span v-else-if="!fb" class="soft">Your formula appears here as you type.</span>
      <span v-else class="soft">No answer.</span>
    </div>
    <p v-if="hint" class="hint">{{ hint }}</p>
    <button v-if="!fb" class="link idk" type="button" @click="giveUp">I don't know</button>

    <div v-if="fb" class="answer">
      <span class="label">The formula</span>
      <Rich class="tex big" :html="fb.answer" />
    </div>
  </div>
</template>

<style scoped>
.write { display: flex; flex-direction: column; gap: 12px; color: var(--graphite); font-weight: 400; }
.uses { margin: 0; font-size: 15px; display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 6px; }
.uses .v :deep(.katex) { font-size: 1.2em; color: var(--ink); }
.uses .soft { flex-basis: 100%; font-size: 13px; }
.line { display: flex; gap: 12px; align-items: stretch; }
.entry {
  flex: 1;
  height: 52px;
  font-size: 24px;
  font-weight: 500;
  padding: 0 14px;
  border: none;
  border-bottom: 3px solid var(--ink);
  background: var(--ink-tint);
  border-radius: 0;
  letter-spacing: 0.01em;
}
.entry:focus-visible { outline: none; background: var(--ink-tint-strong); }
.entry:disabled { opacity: 1; color: var(--graphite); }
.is-right .entry { border-bottom-color: var(--right); background: var(--right-tint); }
.is-wrong .entry { border-bottom-color: var(--mark); background: color-mix(in srgb, var(--mark) 10%, var(--paper)); }
.line .btn { height: 52px; min-width: 110px; }
.preview { min-height: 56px; display: flex; align-items: center; padding: 6px 4px; }
.tex :deep(.katex) { font-size: 28px; }
.big :deep(.katex) { font-size: 30px; }
.hint { margin: 0; color: var(--mark); font-size: 14px; }
.idk { align-self: flex-start; }
.answer {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 16px;
  background: var(--right-tint);
  border-left: 4px solid var(--right);
}
.answer .label { color: var(--right); }
</style>
