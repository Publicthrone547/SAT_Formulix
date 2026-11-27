<script setup lang="ts">
// One answer bubble, the oval a student fills in. The form prints its
// outline and number in the topic's ink; a mark fills it with that ink (or
// --bubble); the grading machine strikes a wrong mark in red; the right
// answer gets a thick green ring.
//
//   mark: empty | filled | struck (filled, with a red stroke) | ring
//         | half (learning) | aside (dotted outline)
withDefaults(defineProps<{ label?: string | number; mark?: string; small?: boolean }>(), {
  label: "",
  mark: "empty",
  small: false,
});
</script>

<template>
  <span class="bubble" :class="[`is-${mark}`, { small }]" aria-hidden="true">
    <span class="num">{{ label }}</span>
    <span class="fill" />
    <span class="strike" />
  </span>
</template>

<style scoped>
.bubble {
  --w: 30px;
  --h: 22px;
  --line: 1.5px;
  position: relative;
  display: inline-grid;
  place-items: center;
  flex: none;
  width: var(--w);
  height: var(--h);
  border-radius: 50%;
  box-shadow: inset 0 0 0 var(--line) var(--ink);
  color: var(--ink);
  transition: box-shadow 120ms var(--ease-out);
}
.small {
  --w: 12px;
  --h: 8px;
  --line: 1px;
}
.num {
  font-size: 13px;
  font-weight: 600;
  font-stretch: 80%;
  font-variant-numeric: tabular-nums;
  line-height: 1;
  transition: opacity 80ms linear;
}
.fill {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  background: var(--bubble, var(--ink));
  transform: scale(0);
  transition: transform 140ms var(--ease-out);
}
.strike {
  position: absolute;
  left: -3px;
  right: -3px;
  top: 50%;
  height: 2px;
  margin-top: -1px;
  background: var(--mark);
  transform: rotate(-24deg) scaleX(0);
  transform-origin: left center;
  transition: transform 160ms var(--ease-out);
}
.small .strike { left: -2px; right: -2px; height: 1.5px; }

.is-filled .fill,
.is-struck .fill { transform: scale(1); }
.is-filled .num,
.is-struck .num { opacity: 0; }
.is-struck .strike { transform: rotate(-24deg) scaleX(1); }
.is-ring { box-shadow: inset 0 0 0 var(--line) var(--right), 0 0 0 3px var(--right); color: var(--right); }
.is-half .fill {
  transform: scale(1);
  clip-path: inset(0 50% 0 0);
}
.is-aside {
  box-shadow: none;
  outline: var(--line) dotted var(--graphite-soft);
  outline-offset: calc(-1 * var(--line));
}
</style>
