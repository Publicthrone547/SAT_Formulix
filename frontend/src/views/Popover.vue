<script setup lang="ts">
// The panel under the menu bar item: how many are due, the board, the two
// ways to study and the reminder controls.
import { computed, onMounted } from "vue";
import { api, useMock } from "../api";
import { initStore, snap } from "../store";
import Board from "../components/Board.vue";
import ReminderControls from "../components/ReminderControls.vue";
import { pl, tr } from "../i18n";

onMounted(initStore);
// In the browser mock, show the panel at the size of the real one.
const framed = useMock;

const t = computed(() => snap.value?.today);
const idle = computed(() => !!t.value && t.value.due + t.value.newReady === 0);

async function go(kind: string) {
  await api.StartSession("", idle.value ? "ahead" : "due", kind);
  api.OpenMain(false);
}
</script>

<template>
  <div v-if="snap && t" class="pop" :class="{ framed }">
    <header class="ph">
      <span class="wordmark">Formulix</span>
      <button class="link small" type="button" @click="api.OpenMain(false)">{{ tr("Open the window", "Открыть окно") }}</button>
    </header>

    <section class="hero">
      <div class="due">
        <span class="n num">{{ t.due }}</span>
        <span class="w">{{ tr(t.due === 1 ? "formula is due" : "formulas are due", `${pl(t.due, "", "", "формулу", "формулы", "формул")} пора повторить`) }}</span>
        <span class="faint small num">{{ tr(`${t.lit} of ${t.totalCards} lit`, `${t.lit} из ${t.totalCards} горят`) }}</span>
      </div>
      <div class="mini"><Board /></div>
    </section>

    <div class="acts">
      <button class="btn" type="button" @click="go('choose')">{{ idle ? tr("Choose ahead", "Повторить заранее") : tr("Choose now", "Выбирать") }}</button>
      <button class="btn quiet" type="button" :disabled="!t.writeTotal" @click="go('write')">{{ tr("Write", "Писать") }}</button>
    </div>

    <section class="panel"><ReminderControls compact /></section>

    <footer class="pf">
      <span v-if="t.streak" class="faint small"><span class="num">{{ t.streak }}</span> {{ pl(t.streak, "day", "days", "день", "дня", "дней") }} {{ tr("in a row", "подряд") }}</span>
      <button class="link small danger" type="button" @click="api.Quit()">{{ tr("Quit Formulix", "Выйти") }}</button>
    </footer>
  </div>
</template>

<style scoped>
.pop {
  height: 100vh;
  background: var(--bg);
  padding: 16px 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  overflow: hidden;
}
.pop.framed { width: 340px; height: 500px; box-shadow: 0 0 0 1px var(--line-2); }
.ph { display: flex; align-items: center; justify-content: space-between; }
.hero { display: grid; grid-template-columns: minmax(0, 1fr) 132px; gap: 14px; align-items: center; }
.due { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.due .n { font-size: 72px; line-height: 0.88; font-weight: 800; font-stretch: 78%; color: var(--amber); }
.due .w { font-size: 16px; font-weight: 600; margin-top: 6px; }
.mini { width: 132px; height: 132px; }
.acts { display: grid; grid-template-columns: 1.4fr 1fr; gap: 8px; }
.panel { padding: 14px; }
.pf { margin-top: auto; display: flex; justify-content: space-between; align-items: center; }
.pf .link { margin-left: auto; }
</style>
