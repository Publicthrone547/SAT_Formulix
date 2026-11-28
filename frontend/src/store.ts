// One reactive snapshot, replaced on every "state" event. The window holds
// no state of its own except what is purely visual: which view is open, the
// chip selected before it is confirmed, the "Other" form, the search text.
import { ref, shallowRef } from "vue";
import { api, initApi, on, errMsg, type Snapshot } from "./api";

export const snap = shallowRef<Snapshot | null>(null);
export const error = ref("");

/** The view shown when no session is open. */
export const view = ref<"today" | "library" | "settings">("today");

/** The topic chosen on Today ("" for every topic), and the card to open in
 *  the list of formulas after a click on its cell. */
export const scope = ref("");
export const focusCard = ref("");

let started = false;

export async function initStore() {
  if (started) return;
  started = true;
  await initApi();
  on<Snapshot>("state", (d) => {
    snap.value = d;
  });
  await refresh();
}

export async function refresh() {
  try {
    snap.value = await api.Snapshot();
  } catch (e) {
    error.value = errMsg(e);
  }
}

/** Runs a service call that returns a snapshot and shows it. */
export async function run(p: Promise<Snapshot>) {
  try {
    snap.value = await p;
    error.value = "";
  } catch (e) {
    error.value = errMsg(e);
  }
}
