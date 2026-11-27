// Drawing primitives for the figures. Every coordinate is computed from the
// real geometry (a 30-60-90 leg from Math.sqrt(3), an intersection from two
// lines), never placed by eye. The viewBox is 200 × 150.

export type Pt = { x: number; y: number };

export type Shape =
  | { k: "path"; d: string; dash?: boolean; ask?: boolean }
  | { k: "label"; at: Pt; text: string; font: "math" | "main" | "word"; ask?: boolean; rotate?: number; anchor?: "start" | "middle" | "end" };

export type Drawing = Shape[];

export const P = (x: number, y: number): Pt => ({ x, y });
export const add = (a: Pt, b: Pt): Pt => P(a.x + b.x, a.y + b.y);
export const sub = (a: Pt, b: Pt): Pt => P(a.x - b.x, a.y - b.y);
export const mul = (a: Pt, k: number): Pt => P(a.x * k, a.y * k);
export const len = (a: Pt): number => Math.hypot(a.x, a.y);
export const unit = (a: Pt): Pt => mul(a, 1 / (len(a) || 1));
export const mid = (a: Pt, b: Pt): Pt => P((a.x + b.x) / 2, (a.y + b.y) / 2);
export const lerp = (a: Pt, b: Pt, t: number): Pt => P(a.x + (b.x - a.x) * t, a.y + (b.y - a.y) * t);
/** The left-hand normal of a direction (in screen coordinates, y down). */
export const normal = (a: Pt): Pt => unit(P(a.y, -a.x));
export const polar = (c: Pt, r: number, deg: number): Pt =>
  P(c.x + r * Math.cos((deg * Math.PI) / 180), c.y - r * Math.sin((deg * Math.PI) / 180));
export const centroid = (...ps: Pt[]): Pt => mul(ps.reduce(add, P(0, 0)), 1 / ps.length);

const f = (n: number) => Math.round(n * 100) / 100;

/** Where lines a1→a2 and b1→b2 cross. */
export function intersect(a1: Pt, a2: Pt, b1: Pt, b2: Pt): Pt {
  const d = (a1.x - a2.x) * (b1.y - b2.y) - (a1.y - a2.y) * (b1.x - b2.x);
  const t = ((a1.x - b1.x) * (b1.y - b2.y) - (a1.y - b1.y) * (b1.x - b2.x)) / d;
  return lerp(a1, a2, t);
}

export const seg = (a: Pt, b: Pt, o: { dash?: boolean; ask?: boolean } = {}): Shape => ({
  k: "path",
  d: `M${f(a.x)} ${f(a.y)}L${f(b.x)} ${f(b.y)}`,
  ...o,
});

export const poly = (ps: Pt[], close = true, o: { dash?: boolean; ask?: boolean } = {}): Shape => ({
  k: "path",
  d: ps.map((p, i) => `${i ? "L" : "M"}${f(p.x)} ${f(p.y)}`).join("") + (close ? "Z" : ""),
  ...o,
});

/** Half of an ellipse: the front (lower) or back (upper) half. */
export function halfEllipse(c: Pt, rx: number, ry: number, front: boolean, o: { dash?: boolean; ask?: boolean } = {}): Shape {
  const sweep = front ? 0 : 1;
  return {
    k: "path",
    d: `M${f(c.x - rx)} ${f(c.y)}A${f(rx)} ${f(ry)} 0 0 ${sweep} ${f(c.x + rx)} ${f(c.y)}`,
    ...o,
  };
}

export function ellipse(c: Pt, rx: number, ry: number, o: { dash?: boolean; ask?: boolean } = {}): Shape {
  return {
    k: "path",
    d: `M${f(c.x - rx)} ${f(c.y)}A${f(rx)} ${f(ry)} 0 1 0 ${f(c.x + rx)} ${f(c.y)}A${f(rx)} ${f(ry)} 0 1 0 ${f(c.x - rx)} ${f(c.y)}`,
    ...o,
  };
}

export const circle = (c: Pt, r: number, o: { dash?: boolean; ask?: boolean } = {}) => ellipse(c, r, r, o);

/** A circular arc from one angle to another (degrees, counter-clockwise). */
export function arc(c: Pt, r: number, from: number, to: number, o: { dash?: boolean; ask?: boolean } = {}): Shape {
  const a = polar(c, r, from);
  const b = polar(c, r, to);
  const sweepDeg = (((to - from) % 360) + 360) % 360;
  const large = sweepDeg > 180 ? 1 : 0;
  return { k: "path", d: `M${f(a.x)} ${f(a.y)}A${f(r)} ${f(r)} 0 ${large} 0 ${f(b.x)} ${f(b.y)}`, ...o };
}

/** The angle, in degrees counter-clockwise from the x axis, of a direction. */
export const angleOf = (d: Pt) => (Math.atan2(-d.y, d.x) * 180) / Math.PI;

/** An arc marking the angle at vertex v between the rays toward a and b. */
export function angleMark(v: Pt, a: Pt, b: Pt, r = 14, o: { ask?: boolean } = {}): Shape {
  let from = angleOf(sub(a, v));
  let to = angleOf(sub(b, v));
  let sweep = (((to - from) % 360) + 360) % 360;
  if (sweep > 180) {
    [from, to] = [to, from];
    sweep = 360 - sweep;
  }
  return arc(v, r, from, from + sweep, o);
}

/** The small square that marks a right angle at v, along the rays to a and b. */
export function rightAngle(v: Pt, a: Pt, b: Pt, s = 9): Shape {
  const u = mul(unit(sub(a, v)), s);
  const w = mul(unit(sub(b, v)), s);
  return poly([add(v, u), add(add(v, u), w), add(v, w)], false);
}

export const math = (at: Pt, text: string, o: { ask?: boolean; anchor?: "start" | "middle" | "end" } = {}): Shape => ({ k: "label", at, text, font: "math", ...o });
export const main = (at: Pt, text: string, o: { anchor?: "start" | "middle" | "end" } = {}): Shape => ({ k: "label", at, text, font: "main", ...o });
export const word = (at: Pt, text: string, o: { rotate?: number; anchor?: "start" | "middle" | "end" } = {}): Shape => ({ k: "label", at, text, font: "word", ...o });
/** The "?" on the quantity being asked about. */
export const ask = (at: Pt): Shape => ({ k: "label", at, text: "?", font: "main", ask: true });

/** A label beside the middle of a segment, pushed out along its normal. */
export function beside(a: Pt, b: Pt, d: number): Pt {
  return add(mid(a, b), mul(normal(sub(b, a)), d));
}
