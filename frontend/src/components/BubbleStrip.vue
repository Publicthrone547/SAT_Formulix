<script setup lang="ts">
// One small bubble per card, in deck order: the progress of a topic.
import Bubble from "./Bubble.vue";
import type { Bubble as B } from "../api";

defineProps<{ bubbles: B[] }>();

const marks: Record<string, string> = { new: "empty", learning: "half", known: "filled", trouble: "struck", aside: "aside" };
</script>

<template>
  <span class="strip">
    <span v-for="b in bubbles" :key="b.id" :title="`${b.title}: ${b.status === 'aside' ? 'set aside' : b.status}`" class="cell">
      <Bubble small :mark="marks[b.status] ?? 'empty'" />
    </span>
  </span>
</template>

<style scoped>
.strip { --bubble: var(--fill); display: flex; flex-wrap: wrap; gap: 5px 4px; align-items: center; }
.cell { display: inline-flex; }
</style>
