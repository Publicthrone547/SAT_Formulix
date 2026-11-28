<script setup lang="ts">
// The session as a row of segments, one per item: green for right, coral
// for wrong, grey for a note that was read, amber for the current one.
defineProps<{ rail: string[] }>();
</script>

<template>
  <div class="sbar" aria-hidden="true">
    <span v-for="(m, i) in rail" :key="i" class="seg" :class="m" />
  </div>
</template>

<style scoped>
.sbar { display: flex; gap: 2px; height: 4px; padding: 0 var(--pad); }
.seg { flex: 1; min-width: 1px; border-radius: 2px; background: var(--panel-2); transition: background-color 200ms var(--ease); }
.right { background: var(--good); }
.wrong { background: var(--bad); }
.read { background: var(--text-3); }
.current { background: var(--amber); }
</style>
