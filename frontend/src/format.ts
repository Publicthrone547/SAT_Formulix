// Small pure helpers for durations and counts, in English or Russian. Durations are written one way
// everywhere: "48 s", "12 min", "3 h", "2 days", "1 week", "3 weeks",
// "1 month". Countdowns show mm:ss under an hour.

import { ruPlural, type Lang } from "./i18n";

const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;

export function plural(n: number, one: string, many: string): string {
  return n === 1 ? `1 ${one}` : `${n} ${many}`;
}

export function formatDuration(ms: number, lang: Lang = "en"): string {
  const d = Math.max(0, ms);
  const ru = lang === "ru";
  if (d < MIN) return `${Math.floor(d / 1000)} ${ru ? "с" : "s"}`;
  if (d < HOUR) return `${Math.floor(d / MIN)} ${ru ? "мин" : "min"}`;
  if (d < DAY) return `${Math.floor(d / HOUR)} ${ru ? "ч" : "h"}`;
  const days = Math.floor(d / DAY);
  if (ru) {
    if (days < 7) return `${days} ${ruPlural(days, "день", "дня", "дней")}`;
    if (days < 30) return `${Math.floor(days / 7)} ${ruPlural(Math.floor(days / 7), "неделя", "недели", "недель")}`;
    return `${Math.floor(days / 30)} ${ruPlural(Math.floor(days / 30), "месяц", "месяца", "месяцев")}`;
  }
  if (days < 7) return plural(days, "day", "days");
  if (days < 30) return plural(Math.floor(days / 7), "week", "weeks");
  return plural(Math.floor(days / 30), "month", "months");
}

export function formatMinutes(m: number, lang: Lang = "en"): string {
  return formatDuration(m * MIN, lang);
}

/** The label of a repeat chip: an interval, "Don't repeat" (0) or "Other" (-1). */
export function chipLabel(minutes: number, lang: Lang = "en"): string {
  if (minutes === -1) return lang === "ru" ? "Другое" : "Other";
  if (minutes === 0) return lang === "ru" ? "Не повторять" : "Don't repeat";
  return formatMinutes(minutes, lang);
}

/** A live countdown: mm:ss under an hour, else the duration text. */
export function countdown(ms: number, lang: Lang = "en"): string {
  const d = Math.max(0, ms);
  if (d >= HOUR) return formatDuration(d, lang);
  const total = Math.ceil(d / 1000);
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

/** When a card is due, for the library: "due now", "in 3 days", "new". */
export function dueText(dueAt: number, now: number, lang: Lang = "en"): string {
  const ru = lang === "ru";
  if (!dueAt) return ru ? "новая" : "new";
  if (dueAt <= now) return ru ? "пора" : "due now";
  return `${ru ? "через" : "in"} ${formatDuration(dueAt - now, lang)}`;
}

/** Minutes from the "Other" form; 0 when the input is not a positive number. */
export function otherMinutes(value: string, unit: "minutes" | "hours" | "days"): number {
  const n = Number(value.replace(",", "."));
  if (!isFinite(n) || n <= 0) return 0;
  const f = unit === "days" ? 1440 : unit === "hours" ? 60 : 1;
  return Math.max(1, Math.round(n * f));
}

export function formulasDue(n: number, lang: Lang = "en"): string {
  if (lang === "ru") return n === 0 ? "Нечего повторять." : `Пора повторить ${n} ${ruPlural(n, "формулу", "формулы", "формул")}.`;
  if (n === 0) return "Nothing is due.";
  return n === 1 ? "1 formula is due." : `${n} formulas are due.`;
}

/** "14:05", or "tomorrow at 09:00" when the time is on a later day. */
export function clockTime(at: number, now: number, lang: Lang = "en"): string {
  const d = new Date(at);
  const t = d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
  const today = new Date(now);
  if (d.toDateString() === today.toDateString()) return t;
  const tomorrow = new Date(now + 86_400_000);
  if (lang === "ru") {
    if (d.toDateString() === tomorrow.toDateString()) return `завтра в ${t}`;
    return `${d.toLocaleDateString("ru-RU", { weekday: "long" })}, ${t}`;
  }
  if (d.toDateString() === tomorrow.toDateString()) return `tomorrow at ${t}`;
  return `${d.toLocaleDateString("en-GB", { weekday: "long" })} at ${t}`;
}

/** The one sentence that says what the reminders will do next. */
export function reminderText(r: { status: string; nextAt: number; snoozedUntil: number }, now: number, lang: Lang = "en"): string {
  if (lang === "ru") {
    switch (r.status) {
      case "off":
        return "Напоминания выключены.";
      case "snoozed":
        return `Отложены до ${clockTime(r.snoozedUntil, now, lang)}.`;
      case "idle":
        return "Пока нечего повторять, напоминаний не будет.";
    }
    if (r.nextAt <= now + 30_000) return "Напоминание уже в пути.";
    const t = clockTime(r.nextAt, now, lang);
    return t.includes(" ") ? `Следующее напоминание: ${t}.` : `Следующее напоминание в ${t}.`;
  }
  switch (r.status) {
    case "off":
      return "Reminders are off.";
    case "snoozed":
      return `Snoozed until ${clockTime(r.snoozedUntil, now)}.`;
    case "idle":
      return "No reminder until a formula is due.";
  }
  if (r.nextAt <= now + 30_000) return "A reminder is on its way.";
  const t = clockTime(r.nextAt, now);
  return t.includes("at") ? `Next reminder ${t}.` : `Next reminder at ${t}.`;
}
