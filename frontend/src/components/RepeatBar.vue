<script setup lang="ts">
// "Repeat in" and the interval chips. A chip is round-ended like a bubble
// and fills with graphite when selected. "Other" opens a small inline form.
import type { Chip } from "../api";
import { nextTick, ref, watch } from "vue";

const props = defineProps<{ chips: Chip[]; selected: number; label?: string }>();
const emit = defineEmits<{ select: [i: number]; submit: [] }>();
const value = defineModel<string>("value", { default: "2" });
const unit = defineModel<"minutes" | "hours" | "days">("unit", { default: "days" });

const input = ref<HTMLInputElement | null>(null);
const isOther = (i: number) => props.chips[i]?.minutes === -1;

watch(
  () => props.selected,
  async (i) => {
    if (isOther(i)) {
      await nextTick();
      input.value?.focus();
      input.value?.select();
    }
  },
);
</script>

<template>
  <div class="repeat">
    <span class="lbl label">{{ label ?? "Repeat in" }}</span>
    <div class="chips" role="radiogroup" :aria-label="label ?? 'Repeat in'">
      <button
        v-for="(c, i) in chips"
        :key="c.label"
        type="button"
        role="radio"
        class="chip"
        :class="{ on: i === selected }"
        :aria-checked="i === selected"
        @click="emit('select', i)"
      >
        {{ c.label }}
      </button>
    </div>
    <div v-if="isOther(selected)" class="other">
      <input
        ref="input"
        v-model="value"
        class="field"
        inputmode="decimal"
        aria-label="How many"
        @keydown.enter.prevent="emit('submit')"
      />
      <select v-model="unit" class="field" aria-label="Unit">
        <option value="minutes">minutes</option>
        <option value="hours">hours</option>
        <option value="days">days</option>
      </select>
    </div>
  </div>
</template>

<style scoped>
.repeat { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 14px; }
.lbl { flex: none; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.other { display: flex; gap: 8px; align-items: center; }
input.field { width: 64px; }
</style>
