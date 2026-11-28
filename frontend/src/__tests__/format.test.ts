import { describe, expect, it, vi } from "vitest";

// The helpers take the language as an argument; keep the app runtime out.
vi.mock("../store", () => ({ snap: { value: null } }));
import { countdown, dueText, formatDuration, formatMinutes, formulasDue, otherMinutes } from "../format";

describe("format", () => {
  it("writes durations at each boundary", () => {
    const s = 1000, m = 60 * s, h = 60 * m, d = 24 * h;
    const cases: [number, string][] = [
      [0, "0 s"], [48 * s, "48 s"], [59 * s, "59 s"], [m, "1 min"], [59 * m, "59 min"], [h, "1 h"],
      [23 * h, "23 h"], [d, "1 day"], [6 * d, "6 days"], [7 * d, "1 week"], [29 * d, "4 weeks"],
      [30 * d, "1 month"], [65 * d, "2 months"], [-5, "0 s"],
    ];
    for (const [ms, want] of cases) expect(formatDuration(ms)).toBe(want);
  });

  it("names the steps", () => {
    expect([1, 10, 1440, 4320, 10080, 43200].map((m) => formatMinutes(m))).toEqual([
      "1 min", "10 min", "1 day", "3 days", "1 week", "1 month",
    ]);
  });

  it("counts down", () => {
    expect(countdown(12 * 60_000 + 40_000)).toBe("12:40");
    expect(countdown(999)).toBe("00:01");
    expect(countdown(0)).toBe("00:00");
    expect(countdown(59 * 60_000 + 59_500)).toBe("60:00");
    expect(countdown(60 * 60_000)).toBe("1 h");
  });

  it("says when a card is due", () => {
    expect(dueText(0, 100)).toBe("new");
    expect(dueText(50, 100)).toBe("due now");
    expect(dueText(100 + 3 * 86_400_000, 100)).toBe("in 3 days");
  });

  it("reads the Other form", () => {
    expect(otherMinutes("2", "hours")).toBe(120);
    expect(otherMinutes("1,5", "days")).toBe(2160);
    expect(otherMinutes("0", "minutes")).toBe(0);
    expect(otherMinutes("x", "minutes")).toBe(0);
    expect(otherMinutes("0.2", "minutes")).toBe(1);
  });

  it("states what is due", () => {
    expect(formulasDue(0)).toBe("Nothing is due.");
    expect(formulasDue(1)).toBe("1 formula is due.");
    expect(formulasDue(23)).toBe("23 formulas are due.");
  });
});

import { clockTime, reminderText } from "../format";

describe("reminder text", () => {
  const now = new Date(2026, 10, 28, 13, 0).getTime();
  it("says what comes next", () => {
    expect(reminderText({ status: "off", nextAt: 0, snoozedUntil: 0 }, now)).toBe("Reminders are off.");
    expect(reminderText({ status: "idle", nextAt: 0, snoozedUntil: 0 }, now)).toBe("No reminder until a formula is due.");
    expect(reminderText({ status: "scheduled", nextAt: new Date(2026, 10, 28, 14, 5).getTime(), snoozedUntil: 0 }, now)).toBe("Next reminder at 14:05.");
    expect(reminderText({ status: "scheduled", nextAt: new Date(2026, 10, 29, 9, 0).getTime(), snoozedUntil: 0 }, now)).toBe("Next reminder tomorrow at 09:00.");
    expect(reminderText({ status: "scheduled", nextAt: now + 1000, snoozedUntil: 0 }, now)).toBe("A reminder is on its way.");
    expect(reminderText({ status: "snoozed", nextAt: 0, snoozedUntil: new Date(2026, 10, 28, 15, 20).getTime() }, now)).toBe("Snoozed until 15:20.");
    expect(clockTime(now, now)).toBe("13:00");
  });
});

describe("russian", () => {
  it("writes durations and counts in Russian", () => {
    const d = 86_400_000;
    expect(formatDuration(48_000, "ru")).toBe("48 с");
    expect(formatDuration(12 * 60_000, "ru")).toBe("12 мин");
    expect(formatDuration(d, "ru")).toBe("1 день");
    expect(formatDuration(3 * d, "ru")).toBe("3 дня");
    expect(formatDuration(5 * d, "ru")).toBe("5 дней");
    expect(formatDuration(21 * d, "ru")).toBe("3 недели");
    expect(formatDuration(30 * d, "ru")).toBe("1 месяц");
    expect(formulasDue(1, "ru")).toBe("Пора повторить 1 формулу.");
    expect(formulasDue(22, "ru")).toBe("Пора повторить 22 формулы.");
    expect(formulasDue(15, "ru")).toBe("Пора повторить 15 формул.");
    expect(dueText(0, 1, "ru")).toBe("новая");
    expect(dueText(1 + 3 * d, 1, "ru")).toBe("через 3 дня");
  });

  it("says what the reminders will do in Russian", () => {
    const now = new Date(2026, 10, 28, 13, 0).getTime();
    expect(reminderText({ status: "scheduled", nextAt: new Date(2026, 10, 28, 14, 5).getTime(), snoozedUntil: 0 }, now, "ru")).toBe("Следующее напоминание в 14:05.");
    expect(reminderText({ status: "scheduled", nextAt: new Date(2026, 10, 29, 9, 0).getTime(), snoozedUntil: 0 }, now, "ru")).toBe("Следующее напоминание: завтра в 09:00.");
    expect(reminderText({ status: "off", nextAt: 0, snoozedUntil: 0 }, now, "ru")).toBe("Напоминания выключены.");
  });
});
