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
  <section class="settings">
    <h2 class="sec">Studying</h2>
    <dl class="rows">
      <div class="r">
        <dt><label for="newper">New formulas per day</label></dt>
        <dd class="chips">
          <button type="button" class="chip" :class="{ on: all }" :aria-pressed="all" @click="save({ newPerDay: 999 })">All of them</button>
          <span class="soft">or</span>
          <input id="newper" class="field num" type="number" min="0" max="169" :value="all ? '' : s.newPerDay" placeholder="15" @change="setNew" />
        </dd>
      </div>
      <div class="r">
        <dt>Order</dt>
        <dd class="chips" role="radiogroup" aria-label="Order">
          <button type="button" role="radio" class="chip" :class="{ on: s.order === 'shuffled' }" :aria-checked="s.order === 'shuffled'" @click="save({ order: 'shuffled' })">Shuffled</button>
          <button type="button" role="radio" class="chip" :class="{ on: s.order === 'topic' }" :aria-checked="s.order === 'topic'" @click="save({ order: 'topic' })">By topic</button>
        </dd>
      </div>
      <div class="r">
        <dt>Suggest</dt>
        <dd class="chips" role="radiogroup" aria-label="Suggest">
          <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'steps' }" :aria-checked="s.suggest === 'steps'" @click="save({ suggest: 'steps' })">Smart steps</button>
          <button type="button" role="radio" class="chip" :class="{ on: s.suggest === 'fixed' }" :aria-checked="s.suggest === 'fixed'" @click="save({ suggest: 'fixed' })">Always the same</button>
          <span v-if="s.suggest === 'fixed'" class="fixed">
            <input class="field num" type="number" min="1" aria-label="Interval" :value="fixedValue" @change="setFixed(Number(($event.target as HTMLInputElement).value), fixedUnit)" />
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
      <div class="r"><dt>Skip reference-sheet formulas</dt><dd><Toggle v-model="skipSheet" label="Skip reference-sheet formulas" /></dd></div>
    </dl>

    <h2 class="sec">Reminders</h2>
    <ReminderControls class="remblock" />

    <h2 class="sec">This Mac</h2>
    <dl class="rows">
      <div class="r"><dt>Open Formulix at login</dt><dd><Toggle v-model="atLogin" label="Open Formulix at login" /></dd></div>
      <div class="r">
        <dt>Progress is saved in {{ sys.dataDir }}</dt>
        <dd><button class="link" type="button" @click="api.OpenDataFolder()">Show data folder</button></dd>
      </div>
      <div class="r">
        <dt>Every answer and schedule</dt>
        <dd>
          <button v-if="!erasing" class="link danger" type="button" @click="erasing = true">Erase all progress</button>
        </dd>
      </div>
      <div v-if="erasing" class="erase">
        <p>Every answer and schedule will be deleted. Settings stay. Type ERASE to confirm.</p>
        <div class="eraserow">
          <input v-model="phrase" class="field" aria-label="Type ERASE" autocomplete="off" @keydown.enter.prevent="erase" />
          <button class="btn danger" type="button" :disabled="phrase.trim() !== 'ERASE'" @click="erase">Erase all progress</button>
          <button class="link" type="button" @click="erasing = false; phrase = ''">Cancel</button>
        </div>
        <p v-if="eraseError" class="err">{{ eraseError }}</p>
      </div>
    </dl>

    <p class="version label soft">Formulix {{ sys.version }}</p>
  </section>
</template>

<style scoped>
.settings { display: flex; flex-direction: column; flex: 1; }
.sec { font-size: 16px; font-weight: 600; margin: 0 0 6px; }
.rows { margin: 0 0 28px; border-top: 1px solid var(--ink-rule); }
.r {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  min-height: 52px;
  padding: 8px 0;
  border-bottom: 1px solid var(--ink-rule);
}
dt { font-size: 15px; }
dd { margin: 0; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; justify-content: flex-end; }
.num { width: 64px; text-align: right; }
.fixed { display: inline-flex; gap: 8px; margin-left: 6px; }
.times { gap: 10px; }
.btn.small { height: 34px; padding: 0 14px; font-size: 14px; }
.btn.danger { background: var(--mark); }
.erase { padding: 12px 0 16px; border-bottom: 1px solid var(--ink-rule); }
.erase p { margin: 0 0 10px; }
.eraserow { display: flex; align-items: center; gap: 14px; }
.eraserow .field { width: 120px; }
.err { color: var(--mark); font-size: 14px; margin-top: 8px !important; }
.remblock { margin-bottom: 28px; }
.version { margin-top: auto; padding-top: 12px; }
</style>
