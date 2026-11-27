<script setup lang="ts">
import { computed, onMounted } from "vue";
import { error, initStore, snap, view } from "./store";
import { useMock } from "./api";
import Study from "./views/Study.vue";
import Today from "./views/Today.vue";
import Library from "./views/Library.vue";
import Settings from "./views/Settings.vue";

onMounted(() => {
  if (useMock) {
    const v = new URLSearchParams(location.search).get("view");
    if (v === "library" || v === "settings") view.value = v;
  }
  initStore();
});

const session = computed(() => snap.value?.session ?? null);
</script>

<template>
  <div class="desk">
    <div class="titlebar drag" />
    <main class="sheet">
      <template v-if="snap">
        <Study v-if="session" :s="session" />
        <template v-else>
          <header class="masthead">
            <button class="wordmark plain" type="button" @click="view = 'today'">Formulix</button>
            <nav>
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
