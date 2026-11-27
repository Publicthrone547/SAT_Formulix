// The app clock in the window: real time, shifted to agree with the
// snapshot's "now" (which may come from a test clock).
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { snap } from "./store";

let skew = 0;
watch(snap, (s) => {
  if (s) skew = s.now - Date.now();
});

/** A ref holding the app time, updated every second while mounted. */
export function useNow() {
  const now = ref(Date.now() + skew);
  let t: number | undefined;
  onMounted(() => {
    t = window.setInterval(() => (now.value = Date.now() + skew), 1000);
  });
  onBeforeUnmount(() => window.clearInterval(t));
  return now;
}
