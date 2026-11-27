<script setup lang="ts">
// An on/off switch drawn as an answer bubble: filled means on.
import Bubble from "./Bubble.vue";

const on = defineModel<boolean>({ required: true });
defineProps<{ label: string }>();
</script>

<template>
  <button type="button" role="switch" class="toggle" :aria-checked="on" :aria-label="label" @click="on = !on">
    <Bubble :mark="on ? 'filled' : 'empty'" />
    <span class="state">{{ on ? "On" : "Off" }}</span>
  </button>
</template>

<style scoped>
.toggle {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 32px;
  background: none;
  border: none;
  padding: 0;
  cursor: pointer;
}
.toggle:hover :deep(.bubble) { box-shadow: inset 0 0 0 2.5px var(--form); }
.state { font-size: 14px; width: 2em; text-align: left; color: var(--graphite-soft); }
</style>
