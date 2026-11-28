// The interface language. Only the interface is translated: formula names,
// topics, prompts and notes stay in English, the language of the SAT.
import { computed } from "vue";
import { snap } from "./store";

export type Lang = "en" | "ru";

export const lang = computed<Lang>(() => (snap.value?.settings.lang === "ru" ? "ru" : "en"));

/** The English or the Russian text, by the current language. */
export const tr = (en: string, ru: string): string => (lang.value === "ru" ? ru : en);

/** The Russian form for n: one (1, 21), few (2–4, 22–24) or many. */
export function ruPlural(n: number, one: string, few: string, many: string): string {
  const m10 = n % 10;
  const m100 = n % 100;
  if (m10 === 1 && m100 !== 11) return one;
  if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return few;
  return many;
}

/** A counted word in the current language: pl(3, "day", "days", "день", "дня", "дней"). */
export function pl(n: number, en1: string, enMany: string, ru1: string, ruFew: string, ruMany: string): string {
  if (lang.value === "ru") return ruPlural(n, ru1, ruFew, ruMany);
  return n === 1 ? en1 : enMany;
}
