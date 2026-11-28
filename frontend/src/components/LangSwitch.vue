<script setup lang="ts">
// EN / RU: the interface language, switchable from anywhere, including in
// the middle of a session. Formulas and topics stay in English. A click does
// not take the focus, so Enter still confirms and typing goes on in Write.
import { api } from "../api";
import { lang, tr } from "../i18n";
import { run, snap } from "../store";

function set(l: "en" | "ru") {
  if (snap.value && l !== lang.value) run(api.UpdateSettings({ ...snap.value.settings, lang: l }));
}
</script>

<template>
  <span class="lang" role="radiogroup" :aria-label="tr('Language', 'Язык')">
    <button type="button" role="radio" tabindex="-1" @mousedown.prevent :aria-checked="lang === 'en'" :class="{ on: lang === 'en' }" @click="set('en')">EN</button>
    <button type="button" role="radio" tabindex="-1" @mousedown.prevent :aria-checked="lang === 'ru'" :class="{ on: lang === 'ru' }" @click="set('ru')">RU</button>
  </span>
</template>

<style scoped>
.lang { display: inline-flex; flex: none; padding: 2px; border-radius: 8px; background: var(--panel); box-shadow: inset 0 0 0 1px var(--line); }
.lang button { height: 26px; min-width: 34px; border: none; border-radius: 6px; background: none; color: var(--text-3); font-size: 12px; font-weight: 700; cursor: pointer; }
.lang button:hover { color: var(--text); }
.lang button.on { background: var(--panel-2); color: var(--text); box-shadow: inset 0 0 0 1px var(--line-2); }
</style>
