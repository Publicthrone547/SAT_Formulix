// The board: every card as one cell, in deck order. 169 cards make a
// 13 × 13 square.
import { computed } from "vue";
import { snap } from "./store";
import { tr } from "./i18n";

export type Cell = { id: string; title: string; status: string; level: number; topic: string; topicName: string };

export const cells = computed<Cell[]>(() => {
  const out: Cell[] = [];
  for (const t of snap.value?.today.topics ?? []) {
    for (const b of t.bubbles ?? []) out.push({ ...b, topic: t.id, topicName: t.name });
  }
  return out;
});

/** The CSS classes that light a cell. */
export function cellClass(c: { status: string; level: number }): string {
  if (c.status === "aside") return "aside";
  if (c.status === "trouble") return "trouble";
  return `l${c.level}`;
}

/** What a cell's light means, in words. */
export function cellWords(c: { status: string; level: number }): string {
  if (c.status === "aside") return tr("set aside", "отложена");
  if (c.status === "trouble") return tr("needs work", "трудная");
  const en = ["not started", "just started", "holding for a day", "holding for three days", "solid"];
  const ru = ["не начата", "только начата", "держится день", "держится три дня", "выучена"];
  return tr(en[c.level] ?? "", ru[c.level] ?? "");
}

/** The side of the square that holds n cells. */
export const side = (n: number) => Math.max(1, Math.ceil(Math.sqrt(n)));

/** The wake-up sweep of the board plays once per launch. */
export const wake = { played: false };
