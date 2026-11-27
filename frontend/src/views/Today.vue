<script setup lang="ts">
import { api } from "../api";
import { run, snap } from "../store";
import { formulasDue } from "../format";
</script>

<template>
  <section v-if="snap">
    <h1 class="lead">{{ formulasDue(snap.today.due) }}</h1>
    <p>
      <button class="btn" type="button" @click="run(api.StartSession('', 'due'))">Study now</button>
    </p>
  </section>
</template>
