<script setup lang="ts">
// Draws the figure for a card (filled in with the figures milestone).
defineProps<{ id: string }>();
</script>

<template>
  <span class="fig" :data-fig="id" />
</template>
