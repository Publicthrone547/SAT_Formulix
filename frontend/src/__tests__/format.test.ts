import { describe, expect, it } from "vitest";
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
    expect([1, 10, 1440, 4320, 10080, 43200].map(formatMinutes)).toEqual([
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
