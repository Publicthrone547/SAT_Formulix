<script setup lang="ts">
// An on/off switch. On is lit.
const on = defineModel<boolean>({ required: true });
defineProps<{ label: string }>();
</script>

<template>
  <button type="button" role="switch" class="switch" :class="{ on }" :aria-checked="on" :aria-label="label" @click="on = !on">
    <span class="knob" />
  </button>
</template>

<style scoped>
.switch {
  width: 40px;
  height: 24px;
  flex: none;
  border: none;
  border-radius: 999px;
  background: var(--panel-2);
  box-shadow: inset 0 0 0 1px var(--line-2);
  padding: 0;
  cursor: pointer;
  position: relative;
  transition: background-color 160ms var(--ease), box-shadow 160ms var(--ease);
}
.knob {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--text-2);
  transition: transform 160ms var(--ease), background-color 160ms var(--ease);
}
.switch.on { background: var(--amber); box-shadow: none; }
.switch.on .knob { transform: translateX(16px); background: var(--on-amber); }
</style>
