<script setup lang="ts">
// The timing marks down the left edge of the sheet, one per item of the
// session: dark for right or read, red for wrong, green for the current
// item, an outline for what is still ahead. Past 40 items, the 40 around
// the current one are shown.
import { computed } from "vue";

const props = defineProps<{ rail: string[] }>();

const marks = computed(() => {
  const r = props.rail;
  if (r.length <= 40) return r.map((m, i) => ({ m, i }));
  const cur = Math.max(0, r.indexOf("current") === -1 ? r.length - 1 : r.indexOf("current"));
  const from = Math.min(Math.max(0, cur - 20), r.length - 40);
  return r.slice(from, from + 40).map((m, i) => ({ m, i: from + i }));
});
</script>

<template>
  <div class="rail" aria-hidden="true">
    <span v-for="x in marks" :key="x.i" class="mark" :class="x.m" />
  </div>
</template>

<style scoped>
.rail {
  position: absolute;
  left: 10px;
  top: 30px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.mark {
  width: 10px;
  height: 4px;
  box-shadow: inset 0 0 0 1px var(--form-rule);
}
.right, .read { background: var(--graphite); box-shadow: none; }
.wrong { background: var(--mark); box-shadow: none; }
.current { background: var(--form); box-shadow: none; }
</style>
