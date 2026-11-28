<script setup lang="ts">
// "Repeat in" and the interval chips. "Other" opens a small inline form.
import type { Chip } from "../api";
import { nextTick, ref, watch } from "vue";
import { lang, tr } from "../i18n";
import { chipLabel } from "../format";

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
    <span class="lbl">{{ label ?? tr("Repeat in", "Повторить через") }}</span>
    <div class="chips" role="radiogroup" :aria-label="label ?? tr('Repeat in', 'Повторить через')">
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
        {{ chipLabel(c.minutes, lang) }}
      </button>
    </div>
    <div v-if="isOther(selected)" class="other">
      <input
        ref="input"
        v-model="value"
        class="field"
        inputmode="decimal"
        :aria-label="tr('How many', 'Сколько')"
        @keydown.enter.prevent="emit('submit')"
      />
      <select v-model="unit" class="field" :aria-label="tr('Unit', 'Единица')">
        <option value="minutes">{{ tr("minutes", "минут") }}</option>
        <option value="hours">{{ tr("hours", "часов") }}</option>
        <option value="days">{{ tr("days", "дней") }}</option>
      </select>
    </div>
  </div>
</template>

<style scoped>
.repeat { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 14px; min-width: 0; }
.lbl { flex: none; font-size: 13px; color: var(--text-3); }
.other { display: flex; gap: 8px; align-items: center; }
input.field { width: 64px; }
</style>
