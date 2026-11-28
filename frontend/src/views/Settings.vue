<script setup lang="ts">
// Settings. Every change is saved at once.
import { computed, ref } from "vue";
import { api, errMsg, type Settings } from "../api";
import { error, run, snap } from "../store";
import Toggle from "../components/Toggle.vue";
import ReminderControls from "../components/ReminderControls.vue";
import { lang, tr } from "../i18n";

const s = computed(() => snap.value!.settings);
const all = computed(() => s.value.newPerDay >= 169);
const sys = computed(() => snap.value!.system);

function save(patch: Partial<Settings>) {
  run(api.UpdateSettings({ ...s.value, ...patch }));
}

function bool(key: keyof Settings) {
  return computed({ get: () => s.value[key] as boolean, set: (v: boolean) => save({ [key]: v }) });
}
const showNotes = bool("showNotes");
const reverse = bool("reverse");
const lessCommon = bool("includeLessCommon");
const skipSheet = bool("skipSheet");
const atLogin = bool("launchAtLogin");

function setNew(e: Event) {
  const n = Math.round(Number((e.target as HTMLInputElement).value));
  if (Number.isFinite(n) && (e.target as HTMLInputElement).value !== "") save({ newPerDay: Math.max(0, Math.min(999, n)) });
}

// "Always the same": a number and a unit.
const fixedUnit = computed(() => (s.value.fixedMinutes % 1440 === 0 ? "days" : s.value.fixedMinutes % 60 === 0 ? "hours" : "minutes"));
const fixedValue = computed(() => {
  const f = s.value.fixedMinutes;
  return fixedUnit.value === "days" ? f / 1440 : fixedUnit.value === "hours" ? f / 60 : f;
});
function setFixed(value: number, unit: string) {
  const m = Math.round(value * (unit === "days" ? 1440 : unit === "hours" ? 60 : 1));
  if (m >= 1) save({ fixedMinutes: m });
}

const erasing = ref(false);
const phrase = ref("");
const eraseError = ref("");
async function erase() {
  try {
    snap.value = await api.EraseAll(phrase.value);
    erasing.value = false;
    phrase.value = "";
    eraseError.value = "";
    error.value = "";
  } catch (e) {
    eraseError.value = errMsg(e);
  }
}
</script>

<template>
  <section class="settings scroll">
    <div class="cols">
      <section class="panel">
        <h2>{{ tr("Studying", "Учёба") }}</h2>
        <dl>
          <div class="r">
            <dt><label for="newper">{{ tr("New formulas per day", "Новых формул в день") }}</label></dt>
            <dd>
              <button type="button" class="chip" :class="{ on: all }" :aria-pressed="all" @click="save({ newPerDay: 999 })">{{ tr("All of them", "Все") }}</button>
              <span class="dim">{{ tr("or", "или") }}</span>
              <input id="newper" class="field numf" type="number" min="0" max="169" :value="all ? '' : s.newPerDay" placeholder="15" @change="setNew" />
            </dd>
          </div>
          <div class="r">
            <dt>{{ tr("Order", "Порядок") }}</dt>
            <dd role="radiogroup" :aria-label="tr('Order', 'Порядок')">
              <button type="button" role="radio" class="chip" :class="{ on: s.order === 'shuffled' }" :aria-checked="s.order === 'shuffled'" @click="save({ order: 'shuffled' })">{{ tr("Shuffled", "Случайный") }}</button>
              <button type="button" role="radio" class="chip" :class="{ on: s.order === 'topic' }" :aria-checked="s.order === 'topic'" @click="save({ order: 'topic' })">{{ tr("By topic", "По темам") }}</button>
            </dd>
          </div>
          <div class="r">
            <dt>{{ tr("Suggested repeat", "Предлагать повтор") }}</dt>
            <dd role="radiogroup" :aria-label="tr('Suggested repeat', 'Предлагать повтор')">
              <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'steps' }" :aria-checked="s.suggest === 'steps'" @click="save({ suggest: 'steps' })">{{ tr("Smart steps", "Умные шаги") }}</button>
              <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'fixed' }" :aria-checked="s.suggest === 'fixed'" @click="save({ suggest: 'fixed' })">{{ tr("Always the same", "Всегда одинаково") }}</button>
              <span v-if="s.suggest === 'fixed'" class="fixed">
                <input class="field numf" type="number" min="1" aria-label="Interval" :value="fixedValue" @change="setFixed(Number(($event.target as HTMLInputElement).value), fixedUnit)" />
                <select class="field" aria-label="Unit" :value="fixedUnit" @change="setFixed(fixedValue, ($event.target as HTMLSelectElement).value)">
                  <option value="minutes">{{ tr("minutes", "минут") }}</option>
                  <option value="hours">{{ tr("hours", "часов") }}</option>
                  <option value="days">{{ tr("days", "дней") }}</option>
                </select>
              </span>
            </dd>
          </div>
          <div class="r">
            <dt>{{ tr("Language", "Язык") }} <span class="faint small">{{ tr("Formulas and topics stay in English.", "Формулы и темы остаются на английском.") }}</span></dt>
            <dd role="radiogroup" :aria-label="tr('Language', 'Язык')">
              <button type="button" role="radio" class="chip" :class="{ on: lang === 'en' }" :aria-checked="lang === 'en'" @click="save({ lang: 'en' })">English</button>
              <button type="button" role="radio" class="chip" :class="{ on: lang === 'ru' }" :aria-checked="lang === 'ru'" @click="save({ lang: 'ru' })">Русский</button>
            </dd>
          </div>
          <div class="r"><dt>{{ tr("Show notes while studying", "Показывать заметки") }}</dt><dd><Toggle v-model="showNotes" :label="tr('Show notes while studying', 'Показывать заметки')" /></dd></div>
          <div class="r"><dt>{{ tr("Ask in reverse sometimes", "Иногда спрашивать наоборот") }}</dt><dd><Toggle v-model="reverse" :label="tr('Ask in reverse sometimes', 'Иногда спрашивать наоборот')" /></dd></div>
          <div class="r"><dt>{{ tr("Include less common formulas", "Включать редкие формулы") }}</dt><dd><Toggle v-model="lessCommon" :label="tr('Include less common formulas', 'Включать редкие формулы')" /></dd></div>
          <div class="r"><dt>{{ tr("Skip formulas on the SAT reference sheet", "Пропускать формулы из справочного листа SAT") }}</dt><dd><Toggle v-model="skipSheet" :label="tr('Skip formulas on the SAT reference sheet', 'Пропускать формулы из справочного листа SAT')" /></dd></div>
        </dl>
      </section>

      <div class="col">
        <section class="panel"><ReminderControls /></section>

        <section class="panel">
          <h2>{{ tr("This Mac", "Этот Mac") }}</h2>
          <dl>
            <div class="r"><dt>{{ tr("Open Formulix at login", "Запускать Formulix при входе") }}</dt><dd><Toggle v-model="atLogin" :label="tr('Open Formulix at login', 'Запускать Formulix при входе')" /></dd></div>
            <div class="r">
              <dt>{{ tr("Progress is saved in", "Прогресс хранится в") }} <span class="dim">{{ sys.dataDir }}</span></dt>
              <dd><button class="btn quiet sm" type="button" @click="api.OpenDataFolder()">{{ tr("Show folder", "Показать папку") }}</button></dd>
            </div>
            <div class="r">
              <dt>{{ tr("Every answer and schedule", "Все ответы и расписание") }}</dt>
              <dd><button v-if="!erasing" class="link danger" type="button" @click="erasing = true">{{ tr("Erase all progress", "Стереть прогресс") }}</button></dd>
            </div>
            <div v-if="erasing" class="erase">
              <p>{{ tr("Every answer and schedule will be deleted. Settings stay. Type ERASE to confirm.", "Все ответы и расписание будут удалены, настройки останутся. Напиши ERASE для подтверждения.") }}</p>
              <div class="eraserow">
                <input v-model="phrase" class="field" aria-label="Type ERASE" autocomplete="off" @keydown.enter.prevent="erase" />
                <button class="btn danger sm" type="button" :disabled="phrase.trim() !== 'ERASE'" @click="erase">{{ tr("Erase all progress", "Стереть прогресс") }}</button>
                <button class="link" type="button" @click="erasing = false; phrase = ''">{{ tr("Cancel", "Отмена") }}</button>
              </div>
              <p v-if="eraseError" class="err">{{ eraseError }}</p>
            </div>
          </dl>
        </section>

        <p class="version faint small">Formulix {{ sys.version }}</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.settings { height: 100%; padding: var(--gap) var(--pad) var(--pad); }
.cols { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--gap); max-width: 1400px; }
@media (min-width: 1000px) {
  .cols { grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr); align-items: start; }
}
.col { display: flex; flex-direction: column; gap: var(--gap); min-width: 0; }
h2 { font-size: 15px; font-weight: 700; margin-bottom: 8px; }
.r {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  min-height: 52px;
  padding: 8px 0;
  border-top: 1px solid var(--line);
}
dt { font-size: 14px; }
dt .small { display: block; margin-top: 2px; }
dd { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; justify-content: flex-end; }
.numf { width: 68px; text-align: right; }
.fixed { display: inline-flex; gap: 8px; }
.erase { padding: 12px 0 4px; border-top: 1px solid var(--line); display: flex; flex-direction: column; gap: 10px; }
.eraserow { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
.eraserow .field { width: 120px; }
.err { color: var(--bad); font-size: 13px; }
.version { padding: 0 4px; }
</style>
