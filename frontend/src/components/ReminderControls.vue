<script setup lang="ts">
// The reminders at a glance, with their controls: what comes next, on or
// off, snooze or resume, a test, and (in full) how often and between which
// hours.
import { computed, ref } from "vue";
import { api, type Settings } from "../api";
import { run, snap } from "../store";
import { reminderText } from "../format";
import { useNow } from "../clock";
import Toggle from "./Toggle.vue";

const props = withDefaults(defineProps<{ compact?: boolean }>(), { compact: false });

const now = useNow();
const s = computed(() => snap.value!.settings);
const r = computed(() => snap.value!.reminder);
const sys = computed(() => snap.value!.system);
const text = computed(() => reminderText(r.value, now.value));

function save(patch: Partial<Settings>) {
  run(api.UpdateSettings({ ...s.value, ...patch }));
}
const on = computed({ get: () => s.value.remind, set: (v: boolean) => save({ remind: v }) });

const every = computed(() => [
  { label: "30 min", m: 30 },
  { label: "1 hour", m: 60 },
  { label: "2 hours", m: 120 },
  { label: "4 hours", m: 240 },
]);

const toTime = (m: number) => `${String(Math.floor(m / 60) % 24).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`;
function fromTime(v: string, until: boolean) {
  const [h, m] = v.split(":").map(Number);
  if (!Number.isFinite(h) || !Number.isFinite(m)) return;
  let mins = h * 60 + m;
  if (until && mins === 0) mins = 1440;
  save(until ? { remindUntil: mins } : { remindFrom: mins });
}

const sent = ref(false);
async function test() {
  await api.TestReminder();
  sent.value = true;
  window.setTimeout(() => (sent.value = false), 4000);
}

const asking = ref(false);
async function allow() {
  asking.value = true;
  try {
    await api.RequestNotifications();
  } finally {
    asking.value = false;
  }
}
</script>

<template>
  <section class="rem" :class="{ compact: props.compact }">
    <div class="top">
      <svg class="bell" :class="{ off: !s.remind }" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15z M10 20.5a2 2 0 0 0 4 0" />
      </svg>
      <div class="txt">
        <h3>Reminders</h3>
        <p class="status" aria-live="polite">{{ text }}</p>
      </div>
      <Toggle v-model="on" label="Reminders" />
    </div>

    <p v-if="s.remind && !sys.notifications" class="warn">
      macOS has not allowed notifications yet.
      <button class="btn sm" type="button" :disabled="asking" @click="allow">Allow notifications</button>
    </p>

    <div v-if="s.remind" class="acts">
      <button v-if="r.status === 'snoozed'" class="btn quiet sm" type="button" @click="run(api.Resume())">Resume now</button>
      <button v-else class="btn quiet sm" type="button" @click="run(api.Snooze(60))">Snooze 1 hour</button>
      <button class="btn quiet sm" type="button" @click="test">{{ sent ? "Sent" : "Send a test" }}</button>
    </div>

    <dl v-if="!props.compact && s.remind" class="rows">
      <div class="r">
        <dt>At most every</dt>
        <dd class="chips" role="radiogroup" aria-label="At most every">
          <button
            v-for="e in every"
            :key="e.m"
            type="button"
            role="radio"
            class="chip"
            :class="{ on: s.remindEveryMin === e.m }"
            :aria-checked="s.remindEveryMin === e.m"
            @click="save({ remindEveryMin: e.m })"
          >
            {{ e.label }}
          </button>
        </dd>
      </div>
      <div class="r">
        <dt>Between</dt>
        <dd class="times">
          <input class="field" type="time" aria-label="From" :value="toTime(s.remindFrom)" @change="fromTime(($event.target as HTMLInputElement).value, false)" />
          <span class="dim">and</span>
          <input class="field" type="time" aria-label="Until" :value="toTime(s.remindUntil)" @change="fromTime(($event.target as HTMLInputElement).value, true)" />
        </dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.rem { display: flex; flex-direction: column; gap: 14px; }
.top { display: flex; align-items: center; gap: 12px; }
.bell { width: 22px; height: 22px; flex: none; fill: none; stroke: var(--amber); stroke-width: 1.8; stroke-linejoin: round; }
.bell.off { stroke: var(--text-3); }
.txt { flex: 1; min-width: 0; }
h3 { font-size: 15px; font-weight: 700; }
.status { font-size: 13px; color: var(--text-2); }
.acts { display: flex; gap: 8px; flex-wrap: wrap; }
.warn { font-size: 13px; color: var(--bad); display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.r { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 8px 0; flex-wrap: wrap; border-top: 1px solid var(--line); }
dt { font-size: 14px; color: var(--text-2); }
dd { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
</style>
