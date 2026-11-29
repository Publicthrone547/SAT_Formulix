// Typed answers of the practice tasks: reading them and comparing them the
// way the SAT does (fractions and decimals; a long decimal may be cut or
// rounded as long as it fills the five places of the answer grid).

/** "3/4", "0.75", "1,500" or "−2" as a number; null when it is not one. */
export function readNumber(s: string): number | null {
  const t = s.replace(/\s+/g, "").replace(/[−–]/g, "-").replace(/,(?=\d{3}(\D|$))/g, "").replace(/^(-?)(\.)/, "$10.");
  const m = /^(-?\d+(?:\.\d*)?)(?:\/(\d+(?:\.\d*)?))?$/.exec(t);
  if (!m) return null;
  const d = m[2] === undefined ? 1 : Number(m[2]);
  return d === 0 ? null : Number(m[1]) / d;
}

/** Whether a typed answer is one of the accepted ones. */
export function matches(typed: string, answers: string[]): boolean {
  const n = readNumber(typed);
  if (n === null) return false;
  const t = typed.replace(/\s+|-|−|,/g, "");
  const places = /\.(\d+)$/.exec(t)?.[1].length ?? 0;
  return answers.some((a) => {
    const x = readNumber(a);
    if (x === null) return false;
    if (Math.abs(x - n) < 1e-9) return true;
    if (!places || t.length < 5) return false;
    const p = 10 ** places;
    return Math.abs(Math.round(x * p) / p - n) < 1e-9 || Math.abs(Math.trunc(x * p) / p - n) < 1e-9;
  });
}

/** An accepted answer as it is shown: at most four decimals. */
export function shownAnswer(a: string): string {
  return /^-?\d+\.\d{5,}$/.test(a) ? `≈ ${String(Math.round(Number(a) * 1e4) / 1e4)}` : a;
}
