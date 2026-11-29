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
      <button v-if="!fb" class="btn" type="button" :disabled="busy" @click="submit">Check <span class="kbd">↵</span></button>
    </div>

    <p class="uses">
      <Rich v-if="vars.length" class="v" :html="usesLine" />
      <span v-else>The answer is a number.</span>
      <span v-if="vars.includes('θ')" class="theta">Type θ as <code>theta</code></span>
      <span class="faint">Type it like 1/2bh, sqrt(a^2+b^2) or 2pir. π, θ, √ and ² work too.</span>
    </p>

    <div class="preview" aria-live="polite">
      <Rich v-if="preview" class="tex" :html="preview" />
      <span v-else-if="!fb" class="faint">Your formula appears here as you type.</span>
      <span v-else class="faint">No answer.</span>
    </div>
    <p v-if="hint" class="hint">{{ hint }}</p>
    <button v-if="!fb" class="link idk" type="button" @click="giveUp">I don't know, show it</button>

    <div v-if="fb" class="answer">
      <span class="lbl">The formula</span>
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
