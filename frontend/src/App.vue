<script setup lang="ts">
import { computed, onMounted } from "vue";
import { error, initStore, snap, view } from "./store";
import { useMock } from "./api";
import Study from "./views/Study.vue";
import Today from "./views/Today.vue";
import Library from "./views/Library.vue";
import Settings from "./views/Settings.vue";
import Popover from "./views/Popover.vue";
import { api } from "./api";
import { lang, pl, tr } from "./i18n";
import { run } from "./store";

const isPopover = location.hash.startsWith("#/popover") || (useMock && new URLSearchParams(location.search).get("view") === "popover");

onMounted(() => {
  if (useMock) {
    const v = new URLSearchParams(location.search).get("view");
    if (v === "library" || v === "settings") view.value = v;
  }
  initStore();
});

const session = computed(() => snap.value?.session ?? null);
const streak = computed(() => snap.value?.today.streak ?? 0);
const tabs = computed(() => [
  { id: "today" as const, label: tr("Today", "Сегодня") },
  { id: "library" as const, label: tr("Formulas", "Формулы") },
  { id: "settings" as const, label: tr("Settings", "Настройки") },
]);

function setLang(l: "en" | "ru") {
  if (snap.value && l !== lang.value) run(api.UpdateSettings({ ...snap.value.settings, lang: l }));
}
</script>

<template>
  <Popover v-if="isPopover" />
  <template v-else-if="snap">
    <Study v-if="session" :s="session" />
    <div v-else class="app">
      <header class="bar drag">
        <span class="wordmark">Formulix</span>
        <nav>
          <button v-for="t in tabs" :key="t.id" class="tab" :class="{ on: view === t.id }" type="button" @click="view = t.id">
            {{ t.label }}
          </button>
        </nav>
        <span class="right">
        <span v-if="streak > 0" class="streak">
          <span class="cell l4" />
          <span class="num">{{ streak }}</span> {{ pl(streak, "day", "days", "день", "дня", "дней") }} {{ tr("in a row", "подряд") }}
        </span>
        <span class="lang" role="radiogroup" :aria-label="tr('Language', 'Язык')">
          <button type="button" role="radio" :aria-checked="lang === 'en'" :class="{ on: lang === 'en' }" @click="setLang('en')">EN</button>
          <button type="button" role="radio" :aria-checked="lang === 'ru'" :class="{ on: lang === 'ru' }" @click="setLang('ru')">RU</button>
        </span>
        </span>
      </header>
      <p v-if="error" class="apperr">{{ error }}</p>
      <main class="view">
        <Today v-if="view === 'today'" />
        <Library v-else-if="view === 'library'" />
        <Settings v-else />
      </main>
    </div>
  </template>
</template>

<style scoped>
.app { height: 100vh; display: flex; flex-direction: column; }
.bar {
  height: 52px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 28px;
  padding: 0 var(--pad) 0 92px; /* room for the window's traffic lights */
  border-bottom: 1px solid var(--line);
}
nav { display: flex; gap: 4px; }
.tab {
  height: 32px;
  padding: 0 12px;
  border: none;
  border-radius: 8px;
  background: none;
  color: var(--text-2);
  font-weight: 500;
  cursor: pointer;
}
.tab:hover { color: var(--text); }
.tab.on { color: var(--text); background: var(--panel-2); }
.lang { display: inline-flex; padding: 2px; border-radius: 8px; background: var(--panel); box-shadow: inset 0 0 0 1px var(--line); }
.lang button { height: 26px; min-width: 34px; border: none; border-radius: 6px; background: none; color: var(--text-3); font-size: 12px; font-weight: 700; cursor: pointer; }
.lang button:hover { color: var(--text); }
.lang button.on { background: var(--panel-2); color: var(--text); box-shadow: inset 0 0 0 1px var(--line-2); }
.right { margin-left: auto; display: flex; align-items: center; gap: 18px; }
.streak { display: inline-flex; align-items: center; gap: 8px; color: var(--text-2); font-size: 13px; }
.streak .cell { width: 12px; --glow: 6px; }
.streak .num { color: var(--text); font-weight: 700; }
.view { flex: 1; min-height: 0; }
.apperr { padding: 8px var(--pad); color: var(--bad); font-size: 13px; background: var(--panel); }
</style>
