<script setup lang="ts">
// Settings. Every change is saved at once.
import { computed, ref } from "vue";
import { api, errMsg, type Settings } from "../api";
import { error, run, snap } from "../store";
import Toggle from "../components/Toggle.vue";
import ReminderControls from "../components/ReminderControls.vue";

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
        <h2>Studying</h2>
        <dl>
          <div class="r">
            <dt><label for="newper">New formulas per day</label></dt>
            <dd>
              <button type="button" class="chip" :class="{ on: all }" :aria-pressed="all" @click="save({ newPerDay: 999 })">All of them</button>
              <span class="dim">or</span>
              <input id="newper" class="field numf" type="number" min="0" max="169" :value="all ? '' : s.newPerDay" placeholder="15" @change="setNew" />
            </dd>
          </div>
          <div class="r">
            <dt>Order</dt>
            <dd role="radiogroup" aria-label="Order">
              <button type="button" role="radio" class="chip" :class="{ on: s.order === 'shuffled' }" :aria-checked="s.order === 'shuffled'" @click="save({ order: 'shuffled' })">Shuffled</button>
              <button type="button" role="radio" class="chip" :class="{ on: s.order === 'topic' }" :aria-checked="s.order === 'topic'" @click="save({ order: 'topic' })">By topic</button>
            </dd>
          </div>
          <div class="r">
            <dt>Suggested repeat</dt>
            <dd role="radiogroup" aria-label="Suggested repeat">
              <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'steps' }" :aria-checked="s.suggest === 'steps'" @click="save({ suggest: 'steps' })">Smart steps</button>
              <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'fixed' }" :aria-checked="s.suggest === 'fixed'" @click="save({ suggest: 'fixed' })">Always the same</button>
              <span v-if="s.suggest === 'fixed'" class="fixed">
                <input class="field numf" type="number" min="1" aria-label="Interval" :value="fixedValue" @change="setFixed(Number(($event.target as HTMLInputElement).value), fixedUnit)" />
                <select class="field" aria-label="Unit" :value="fixedUnit" @change="setFixed(fixedValue, ($event.target as HTMLSelectElement).value)">
                  <option value="minutes">minutes</option>
                  <option value="hours">hours</option>
                  <option value="days">days</option>
                </select>
              </span>
            </dd>
          </div>
          <div class="r"><dt>Show notes while studying</dt><dd><Toggle v-model="showNotes" label="Show notes while studying" /></dd></div>
          <div class="r"><dt>Ask in reverse sometimes</dt><dd><Toggle v-model="reverse" label="Ask in reverse sometimes" /></dd></div>
          <div class="r"><dt>Include less common formulas</dt><dd><Toggle v-model="lessCommon" label="Include less common formulas" /></dd></div>
          <div class="r"><dt>Skip formulas on the SAT reference sheet</dt><dd><Toggle v-model="skipSheet" label="Skip formulas on the SAT reference sheet" /></dd></div>
        </dl>
      </section>

      <div class="col">
        <section class="panel"><ReminderControls /></section>

        <section class="panel">
          <h2>This Mac</h2>
          <dl>
            <div class="r"><dt>Open Formulix at login</dt><dd><Toggle v-model="atLogin" label="Open Formulix at login" /></dd></div>
            <div class="r">
              <dt>Progress is saved in <span class="dim">{{ sys.dataDir }}</span></dt>
              <dd><button class="btn quiet sm" type="button" @click="api.OpenDataFolder()">Show folder</button></dd>
            </div>
            <div class="r">
              <dt>Every answer and schedule</dt>
              <dd><button v-if="!erasing" class="link danger" type="button" @click="erasing = true">Erase all progress</button></dd>
            </div>
            <div v-if="erasing" class="erase">
              <p>Every answer and schedule will be deleted. Settings stay. Type ERASE to confirm.</p>
              <div class="eraserow">
                <input v-model="phrase" class="field" aria-label="Type ERASE" autocomplete="off" @keydown.enter.prevent="erase" />
                <button class="btn danger sm" type="button" :disabled="phrase.trim() !== 'ERASE'" @click="erase">Erase all progress</button>
                <button class="link" type="button" @click="erasing = false; phrase = ''">Cancel</button>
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
dd { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; justify-content: flex-end; }
.numf { width: 68px; text-align: right; }
.fixed { display: inline-flex; gap: 8px; }
.erase { padding: 12px 0 4px; border-top: 1px solid var(--line); display: flex; flex-direction: column; gap: 10px; }
.eraserow { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
.eraserow .field { width: 120px; }
.err { color: var(--bad); font-size: 13px; }
.version { padding: 0 4px; }
</style>
