<script setup lang="ts">
// Renders HTML from the deck compiler (text and KaTeX). Safe here: the HTML
// was produced at build time from files in the repository.
withDefaults(defineProps<{ html: string; tag?: string }>(), { tag: "span" });
</script>

<template>
  <component :is="tag" class="rich" v-html="html" />
</template>
