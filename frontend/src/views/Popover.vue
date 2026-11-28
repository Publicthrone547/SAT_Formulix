<script setup lang="ts">
// The panel under the menu bar item: how many are due, Study now, the run
// through every formula, progress and the reminder controls.
import { computed, onMounted } from "vue";
import { api, useMock } from "../api";
import { initStore, snap } from "../store";
import { topicColours } from "../palette";
import ReminderControls from "../components/ReminderControls.vue";

onMounted(initStore);
// In the browser mock, show the panel at the size of the real one.
const framed = useMock;

const t = computed(() => snap.value?.today);
const bar = Object.values(topicColours).map((c) => c.fill);
const dueWord = computed(() => (t.value?.due === 1 ? "formula is due" : "formulas are due"));
const known = computed(() => (t.value ? Math.round((100 * t.value.known) / Math.max(1, t.value.totalCards)) : 0));

function study() {
  api.OpenMain(true);
}
async function all() {
  await api.StartSession("", "all", "choose");
  api.OpenMain(false);
}
</script>

<template>
  <div v-if="snap && t" class="pop" :class="{ framed }">
    <div class="colourbar" aria-hidden="true"><span v-for="c in bar" :key="c" :style="{ background: c }" /></div>
    <header class="ph">
      <span class="wordmark">Formulix</span>
      <span class="label soft">{{ t.known }} of {{ t.totalCards }} known</span>
    </header>

    <section class="due">
      <span class="n">{{ t.due }}</span>
      <span class="w">{{ dueWord }}</span>
    </section>
    <div class="meter" role="img" :aria-label="`${known}% known`">
      <span :style="{ width: `${known}%` }" />
    </div>

    <div class="acts">
      <button class="btn" type="button" @click="study">{{ t.due || t.newReady ? "Study now" : "Study ahead" }}</button>
      <button class="btn ghost" type="button" @click="all">Go through all</button>
    </div>

    <ReminderControls compact />

    <footer class="pf">
      <button class="link" type="button" @click="api.OpenMain(false)">Open Formulix</button>
      <button class="link danger" type="button" @click="api.Quit()">Quit</button>
    </footer>
  </div>
</template>

<style scoped>
.pop {
  position: relative;
  height: 100vh;
  background: var(--paper);
  padding: 20px 18px 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow: hidden;
}
.pop.framed { width: 340px; height: 470px; box-shadow: 0 0 0 1px #ccc; }
.ph { display: flex; align-items: baseline; justify-content: space-between; }
.due { display: flex; align-items: baseline; gap: 10px; }
.due .n { font-size: 56px; line-height: 0.9; font-weight: 700; font-stretch: 85%; color: var(--ink); font-variant-numeric: tabular-nums; }
.due .w { font-size: 18px; font-weight: 600; }
.meter { flex: none; height: 8px; background: var(--ink-tint-strong); }
.meter span { display: block; height: 100%; background: var(--fill); }
.acts { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.pf { margin-top: auto; display: flex; justify-content: space-between; }
</style>
