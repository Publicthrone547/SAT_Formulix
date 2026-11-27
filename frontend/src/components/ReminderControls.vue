<script setup lang="ts">
// The reminders at a glance, with their controls: what comes next, on or
// off, snooze or resume, how often, between which hours, and a test.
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

const every = [
  { label: "30 min", m: 30 },
  { label: "1 hour", m: 60 },
  { label: "2 hours", m: 120 },
  { label: "4 hours", m: 240 },
];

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
      <svg class="bell" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15z M10 20.5a2 2 0 0 0 4 0" />
      </svg>
      <p class="status" aria-live="polite">{{ text }}</p>
      <Toggle v-model="on" label="Reminders" />
    </div>

    <div v-if="s.remind" class="acts">
      <button v-if="r.status === 'snoozed'" class="btn ghost small" type="button" @click="run(api.Resume())">Resume now</button>
      <button v-else class="btn ghost small" type="button" @click="run(api.Snooze(60))">Snooze 1 hour</button>
      <button class="link" type="button" @click="test">{{ sent ? "Sent" : props.compact ? "Test" : "Send a test reminder" }}</button>
    </div>

    <p v-if="!sys.notifications" class="warn">
      <template v-if="!props.compact">macOS will not show reminders until you allow them.</template>
      <template v-else>Reminders need permission.</template>
      <button class="link" type="button" :disabled="asking" @click="allow">Allow notifications</button>
    </p>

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
          <span class="soft">and</span>
          <input class="field" type="time" aria-label="Until" :value="toTime(s.remindUntil)" @change="fromTime(($event.target as HTMLInputElement).value, true)" />
        </dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.rem {
  border: 1.5px solid var(--ink);
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: var(--ink-tint);
}
.top { display: flex; align-items: center; gap: 12px; }
.bell { width: 24px; height: 24px; flex: none; fill: none; stroke: var(--ink); stroke-width: 1.8; stroke-linejoin: round; }
.status { margin: 0; font-size: 17px; font-weight: 600; flex: 1; }
.compact { padding: 12px 14px; gap: 8px; }
.compact .status { font-size: 15px; }
.acts { display: flex; align-items: center; gap: 18px; flex-wrap: wrap; }
.btn.small { height: 34px; padding: 0 14px; font-size: 14px; }
.warn { margin: 0; font-size: 14px; color: var(--mark); }
.warn .link { margin-left: 6px; }
.rows { margin: 0; }
.r { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 6px 0; flex-wrap: wrap; }
dt { font-size: 14px; color: var(--graphite-soft); }
dd { margin: 0; display: flex; gap: 6px; flex-wrap: wrap; align-items: center; }
.times { gap: 10px; }
</style>
