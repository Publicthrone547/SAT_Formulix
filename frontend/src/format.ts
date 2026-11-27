// Small pure helpers for durations and counts. Durations are written one way
// everywhere: "48 s", "12 min", "3 h", "2 days", "1 week", "3 weeks",
// "1 month". Countdowns show mm:ss under an hour.

const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;

export function plural(n: number, one: string, many: string): string {
  return n === 1 ? `1 ${one}` : `${n} ${many}`;
}

export function formatDuration(ms: number): string {
  const d = Math.max(0, ms);
  if (d < MIN) return `${Math.floor(d / 1000)} s`;
  if (d < HOUR) return `${Math.floor(d / MIN)} min`;
  if (d < DAY) return `${Math.floor(d / HOUR)} h`;
  const days = Math.floor(d / DAY);
  if (days < 7) return plural(days, "day", "days");
  if (days < 30) return plural(Math.floor(days / 7), "week", "weeks");
  return plural(Math.floor(days / 30), "month", "months");
}

export function formatMinutes(m: number): string {
  return formatDuration(m * MIN);
}

/** A live countdown: mm:ss under an hour, else the duration text. */
export function countdown(ms: number): string {
  const d = Math.max(0, ms);
  if (d >= HOUR) return formatDuration(d);
  const total = Math.ceil(d / 1000);
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

/** When a card is due, for the library: "due now", "in 3 days", "new". */
export function dueText(dueAt: number, now: number): string {
  if (!dueAt) return "new";
  if (dueAt <= now) return "due now";
  return `in ${formatDuration(dueAt - now)}`;
}

/** Minutes from the "Other" form; 0 when the input is not a positive number. */
export function otherMinutes(value: string, unit: "minutes" | "hours" | "days"): number {
  const n = Number(value.replace(",", "."));
  if (!isFinite(n) || n <= 0) return 0;
  const f = unit === "days" ? 1440 : unit === "hours" ? 60 : 1;
  return Math.max(1, Math.round(n * f));
}

export function formulasDue(n: number): string {
  if (n === 0) return "Nothing is due.";
  return n === 1 ? "1 formula is due." : `${n} formulas are due.`;
}
