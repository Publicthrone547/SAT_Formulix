// What was done with the practice tasks while the window is open: the answer
// given to each, and the task each formula was left at.
import { reactive } from "vue";

/** right is null when the answer was shown without trying. */
export type Mark = { picked: string; typed: string; right: boolean | null };

export const marks = reactive(new Map<string, Mark>());
export const places = new Map<string, number>();
