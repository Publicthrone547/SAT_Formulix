<script setup lang="ts">
import { computed, onMounted } from "vue";
import { error, initStore, snap, view } from "./store";
import { useMock } from "./api";
import { paint, topicColours } from "./palette";
import Study from "./views/Study.vue";
import Today from "./views/Today.vue";
import Library from "./views/Library.vue";
import Settings from "./views/Settings.vue";
import Popover from "./views/Popover.vue";

const isPopover = location.hash.startsWith("#/popover") || (useMock && new URLSearchParams(location.search).get("view") === "popover");

onMounted(() => {
  if (useMock) {
    const v = new URLSearchParams(location.search).get("view");
    if (v === "library" || v === "settings") view.value = v;
  }
  initStore();
});

const session = computed(() => snap.value?.session ?? null);
// While studying, the whole window takes the colour of the current topic.
const topic = computed(() => session.value?.item?.topic ?? "");
const bar = Object.values(topicColours).map((c) => c.fill);
</script>

<template>
  <Popover v-if="isPopover" />
  <div v-else class="desk" :class="{ studying: !!session }" :style="paint(topic)">
    <div class="titlebar drag" />
    <main class="sheet">
      <template v-if="snap">
        <Study v-if="session" :s="session" />
        <template v-else>
          <div class="colourbar" aria-hidden="true"><span v-for="c in bar" :key="c" :style="{ background: c }" /></div>
          <header class="masthead">
            <button class="wordmark plain" type="button" @click="view = 'today'">Formulix</button>
            <nav>
              <button class="link" :class="{ active: view === 'today' }" type="button" @click="view = 'today'">Today</button>
              <button class="link" :class="{ active: view === 'library' }" type="button" @click="view = 'library'">
                All formulas
              </button>
              <button class="link" :class="{ active: view === 'settings' }" type="button" @click="view = 'settings'">
                Settings
              </button>
            </nav>
          </header>
          <Today v-if="view === 'today'" />
          <Library v-else-if="view === 'library'" />
          <Settings v-else />
        </template>
      </template>
      <p v-if="error" class="apperr">{{ error }}</p>
    </main>
  </div>
</template>

<style scoped>
.plain { background: none; border: none; padding: 0; cursor: pointer; }
.apperr { margin: 16px 0 0; color: var(--mark); font-size: 14px; }
</style>
