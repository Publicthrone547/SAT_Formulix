// The figures (IMPLEMENTATION.md, appendix D), built from geometry.ts.
// A figure defines the symbols in a prompt; the quantity asked about is
// drawn in form green and marked "?"; a figure never shows the answer.
import {
  P, add, angleMark, arc, ask, beside, centroid, circle, ellipse, halfEllipse, intersect, lerp, main, math, mid,
  mul, normal, polar, poly, rightAngle, seg, sub, unit, word, type Drawing, type Pt,
} from "./geometry";

// --- solids ------------------------------------------------------------------

/** An upright cylinder: top ellipse, sides, bottom with a hidden back half. */
function cylinderBody(c: Pt, rx: number, ry: number, top: number, bottom: number): Drawing {
  const t = P(c.x, top);
  const b = P(c.x, bottom);
  return [
    ellipse(t, rx, ry),
    seg(P(c.x - rx, top), P(c.x - rx, bottom)),
    seg(P(c.x + rx, top), P(c.x + rx, bottom)),
    halfEllipse(b, rx, ry, true),
    halfEllipse(b, rx, ry, false, { dash: true }),
  ];
}

function cylinder(): Drawing {
  const c = P(96, 0), rx = 46, ry = 12, top = 28, bottom = 122;
  return [
    ...cylinderBody(c, rx, ry, top, bottom),
    seg(P(c.x, top), P(c.x + rx, top)),
    math(P(c.x + rx / 2, top - 5), "r"),
    math(P(c.x + rx + 10, (top + bottom) / 2 + 5), "h"),
  ];
}

function pipe(): Drawing {
  const c = P(96, 0), rx = 48, ry = 13, top = 30, bottom = 122;
  const t = P(c.x, top);
  const ir = rx * 0.62;
  return [
    ...cylinderBody(c, rx, ry, top, bottom),
    ellipse(t, ir, ry * 0.62),
    seg(t, P(c.x + rx, top)),
    seg(t, P(c.x - ir, top), { dash: true }),
    math(P(c.x + rx * 0.78, top - 6), "R"),
    math(P(c.x - ir / 2, top + 13), "r"),
    math(P(c.x + rx + 10, (top + bottom) / 2 + 5), "h"),
  ];
}

/** A cone with apex a over base centre o. */
function coneBody(a: Pt, o: Pt, rx: number, ry: number): Drawing {
  return [
    seg(a, P(o.x - rx, o.y)),
    halfEllipse(o, rx, ry, true),
    halfEllipse(o, rx, ry, false, { dash: true }),
  ];
}

function cone(kind: "rh" | "rl" | "slant"): Drawing {
  const a = P(96, 18), o = P(96, 120), rx = 52, ry = 13;
  const right = P(o.x + rx, o.y);
  const d: Drawing = [...coneBody(a, o, rx, ry), seg(o, right), math(P(o.x + rx / 2, o.y - 5), "r")];
  if (kind === "rl") {
    d.push(seg(a, right), math(add(beside(a, right, -10), P(4, 0)), "l"));
    return d;
  }
  d.push(seg(a, o, { dash: true }), rightAngle(o, a, right), math(P(o.x - 10, (a.y + o.y) / 2 + 6), "h"));
  if (kind === "slant") d.push(seg(a, right, { ask: true }), ask(add(beside(a, right, -12), P(4, 0))));
  else d.push(seg(a, right));
  return d;
}

/** A pyramid on base corners (front-left, front-right, back-right, back-left). */
function pyramidBody(base: [Pt, Pt, Pt, Pt], apex: Pt): Drawing {
  const [a, b, c, dd] = base;
  return [
    seg(a, b), seg(b, c),
    seg(c, dd, { dash: true }), seg(dd, a, { dash: true }),
    seg(apex, a), seg(apex, b), seg(apex, c),
    seg(apex, dd, { dash: true }),
  ];
}

function squarePyramid(kind: "sh" | "sl" | "slant"): Drawing {
  // A square base of side 96 seen in oblique projection (depth at 30°, half scale).
  const s = 96, depth = mul(P(Math.cos(Math.PI / 6), -Math.sin(Math.PI / 6)), s * 0.5);
  const a = P(30, 126), b = P(30 + s, 126), c = add(b, depth), dd = add(a, depth);
  const o = centroid(a, b, c, dd);
  const apex = P(o.x, 16);
  const m = mid(a, b);
  const d: Drawing = [...pyramidBody([a, b, c, dd], apex), math(P(m.x, m.y + 17), "s")];
  if (kind === "sh") {
    d.push(seg(apex, o, { dash: true }), rightAngle(o, apex, b), math(P(o.x - 9, (apex.y + o.y) / 2 + 12), "h"));
  } else if (kind === "sl") {
    d.push(seg(apex, m), math(P(m.x - 9, (apex.y + m.y) / 2 + 14), "l"));
  } else {
    d.push(
      seg(apex, o, { dash: true }),
      seg(o, m, { dash: true }),
      math(P(o.x + 7, (apex.y + o.y) / 2), "h"),
      seg(apex, m, { ask: true }),
      ask(P(m.x - 12, (apex.y + m.y) / 2 + 14)),
    );
  }
  return d;
}

function rectPyramid(): Drawing {
  const l = 116, w = 62;
  const depth = mul(P(Math.cos(Math.PI / 6), -Math.sin(Math.PI / 6)), w * 0.6);
  const a = P(22, 128), b = P(22 + l, 128), c = add(b, depth), dd = add(a, depth);
  const o = centroid(a, b, c, dd);
  const apex = P(o.x, 18);
  const m = mid(a, b);
  return [
    ...pyramidBody([a, b, c, dd], apex),
    seg(apex, o, { dash: true }),
    math(P(o.x + 7, (apex.y + o.y) / 2 - 6), "h"),
    math(P(m.x, m.y + 17), "l"),
    math(add(mid(b, c), P(10, 6)), "w"),
    seg(apex, m, { ask: true }),
    ask(P(m.x + 12, (apex.y + m.y) / 2 + 24)),
  ];
}

// --- lines and angles --------------------------------------------------------

/** Two horizontal parallel lines with matching ticks, crossed by one slanted line. */
function parallel(pairs: [number, number]): Drawing {
  const y1 = 48, y2 = 106;
  const t1 = P(62, 142), t2 = P(138, 10);
  const p = intersect(t1, t2, P(0, y1), P(200, y1));
  const q = intersect(t1, t2, P(0, y2), P(200, y2));
  const tick = (x: number, y: number) => poly([P(x - 4, y - 5), P(x + 3, y), P(x - 4, y + 5)], false);
  const up = unit(sub(t2, t1));
  // The four angles at a crossing, in order: upper right, upper left, lower left, lower right.
  const corners = (v: Pt) => [
    [P(v.x + 1, v.y), add(v, up)],
    [add(v, up), P(v.x - 1, v.y)],
    [P(v.x - 1, v.y), sub(v, up)],
    [sub(v, up), P(v.x + 1, v.y)],
  ] as [Pt, Pt][];
  const [i, j] = pairs;
  return [
    seg(P(12, y1), P(188, y1)), seg(P(12, y2), P(188, y2)),
    tick(176, y1), tick(176, y2),
    seg(t1, t2),
    angleMark(p, ...corners(p)[i], 13, { ask: true }),
    angleMark(q, ...corners(q)[j], 13, { ask: true }),
  ];
}

function triParallel(): Drawing {
  const b = P(100, 18), a = P(24, 130), c = P(178, 130);
  const t = 0.46;
  const d = lerp(b, a, t), e = lerp(b, c, t);
  return [
    poly([a, b, c]),
    seg(d, e),
    math(P(b.x, b.y - 4), "B", { anchor: "middle" }),
    math(P(a.x - 8, a.y + 6), "A"),
    math(P(c.x + 8, c.y + 6), "C"),
    math(P(d.x - 12, d.y + 4), "D"),
    math(P(e.x + 10, e.y + 4), "E"),
  ];
}

function hourglass(): Drawing {
  const l = P(30, 24), m = P(108, 24), pp = P(72, 128), q = P(176, 128);
  const r = intersect(l, q, m, pp);
  return [
    seg(l, m), seg(pp, q), seg(l, q), seg(m, pp),
    math(P(l.x - 10, l.y + 4), "L"),
    math(P(m.x + 8, m.y + 4), "M"),
    math(P(pp.x - 12, pp.y + 6), "P"),
    math(P(q.x + 8, q.y + 6), "Q"),
    math(P(r.x + 10, r.y + 5), "R"),
  ];
}

// --- right triangles ---------------------------------------------------------

function t306090(asked: "hyp" | "long"): Drawing {
  const x = 62;
  const c = P(34, 126), a = P(34, 126 - x), b = P(34 + x * Math.sqrt(3), 126);
  return [
    seg(c, a), seg(c, b, { ask: asked === "long" }), seg(a, b, { ask: asked === "hyp" }),
    rightAngle(c, a, b),
    angleMark(b, a, c, 22), angleMark(a, b, c, 14),
    main(P(b.x - 40, b.y - 7), "30°"),
    main(P(a.x + 6, a.y + 28), "60°"),
    math(P(c.x - 12, (a.y + c.y) / 2 + 5), "x"),
    asked === "hyp" ? ask(add(beside(b, a, 12), P(0, 4))) : ask(P((c.x + b.x) / 2, c.y + 18)),
  ];
}

function t454590(asked: "hyp" | "leg"): Drawing {
  const s = 88;
  const c = P(40, 126), a = P(40, 126 - s), b = P(40 + s, 126);
  const d: Drawing = [
    seg(c, a, { ask: asked === "leg" }), seg(c, b), seg(a, b, { ask: asked === "hyp" }),
    rightAngle(c, a, b),
    angleMark(a, b, c, 16), angleMark(b, a, c, 16),
    main(P(a.x + 5, a.y + 34), "45°"),
    main(P(b.x - 44, b.y - 6), "45°"),
  ];
  if (asked === "hyp") {
    d.push(math(P(c.x - 12, (a.y + c.y) / 2 + 5), "x"), math(P((c.x + b.x) / 2, c.y + 18), "x"), ask(add(beside(b, a, 12), P(2, 4))));
  } else {
    d.push(math(add(beside(b, a, 12), P(2, 4)), "c"), ask(P(c.x - 14, (a.y + c.y) / 2 + 5)));
  }
  return d;
}

function altHyp(kind: "length" | "pq"): Drawing {
  const o = P(100, 126), R = 80;
  const a = P(o.x - R, o.y), b = P(o.x + R, o.y);
  const c = polar(o, R, 118); // on the circle on AB, so the angle at C is right
  const d = P(c.x, o.y);
  const shapes: Drawing = [poly([a, c, b]), rightAngle(c, a, b, 8), rightAngle(d, c, b, 7)];
  if (kind === "length") {
    shapes.push(
      seg(c, d, { ask: true }),
      ask(P(c.x + 9, (c.y + d.y) / 2 + 8)),
      math(add(beside(a, c, 9), P(-4, 0)), "b"),
      math(add(beside(c, b, 9), P(4, 0)), "a"),
      math(P(o.x + 30, o.y + 17), "c"),
    );
  } else {
    shapes.push(
      seg(c, d),
      math(P(c.x + 7, (c.y + d.y) / 2 + 8), "h"),
      math(P((a.x + d.x) / 2, o.y + 17), "p"),
      math(P((d.x + b.x) / 2, o.y + 17), "q"),
    );
  }
  return shapes;
}

function rightTriTrig(): Drawing {
  const a = P(18, 120), c = P(138, 120), b = P(138, 38);
  const slope = (Math.atan2(b.y - a.y, b.x - a.x) * 180) / Math.PI;
  return [
    poly([a, c, b]),
    rightAngle(c, a, b),
    angleMark(a, c, b, 20),
    math(P(a.x + 25, a.y - 4), "θ"),
    word(P(c.x + 6, (b.y + c.y) / 2 + 4), "opposite", { anchor: "start" }),
    word(P((a.x + c.x) / 2, a.y + 16), "adjacent", { anchor: "middle" }),
    word(add(beside(a, b, 8), P(0, 0)), "hypotenuse", { rotate: slope, anchor: "middle" }),
  ];
}

// --- circles -----------------------------------------------------------------

function arcFigure(): Drawing {
  const o = P(96, 80), r = 58;
  const from = 8, to = 76;
  return [
    circle(o, r),
    seg(o, polar(o, r, from)), seg(o, polar(o, r, to)),
    arc(o, 14, from, to),
    math(add(o, P(15, -12)), "θ°", { anchor: "start" }),
    math(add(lerp(o, polar(o, r, from), 0.55), P(0, 14)), "r"),
    arc(o, r, from, to, { ask: true }),
    ask(polar(o, r + 12, (from + to) / 2)),
  ];
}

function circleTangent(): Drawing {
  const o = P(82, 82), r = 50, at = 40;
  const t = polar(o, r, at);
  const dir = normal(sub(t, o));
  return [circle(o, r), seg(o, t), seg(add(t, mul(dir, -62)), add(t, mul(dir, 62))), main(P(o.x - 2, o.y + 3), "·")];
}

function circleInSquare(): Drawing {
  const o = P(100, 72), r = 55;
  return [
    poly([P(o.x - r, o.y - r), P(o.x + r, o.y - r), P(o.x + r, o.y + r), P(o.x - r, o.y + r)], true, { ask: true }),
    circle(o, r),
    seg(o, P(o.x + r, o.y)),
    math(P(o.x + r / 2, o.y - 5), "r"),
    ask(P(o.x - r - 11, o.y - r + 6)),
  ];
}

function rectInCircle(): Drawing {
  const o = P(100, 75), r = 62;
  const ps = [32, 148, 212, 328].map((d) => polar(o, r, d));
  return [
    circle(o, r),
    poly(ps),
    seg(ps[1], ps[3], { ask: true }),
    ask(add(lerp(ps[1], ps[3], 0.62), P(4, -10))),
  ];
}

export const figures: Record<string, () => Drawing> = {
  cylinder,
  pipe,
  "cone-rh": () => cone("rh"),
  "cone-rl": () => cone("rl"),
  "cone-slant": () => cone("slant"),
  "pyramid-sh": () => squarePyramid("sh"),
  "pyramid-sl": () => squarePyramid("sl"),
  "pyramid-slant": () => squarePyramid("slant"),
  "rect-pyramid": rectPyramid,
  "parallel-corr": () => parallel([0, 0]),
  "parallel-alt": () => parallel([2, 0]),
  "parallel-same": () => parallel([3, 0]),
  "tri-parallel": triParallel,
  hourglass,
  "tri-306090-hyp": () => t306090("hyp"),
  "tri-306090-long": () => t306090("long"),
  "tri-454590-hyp": () => t454590("hyp"),
  "tri-454590-leg": () => t454590("leg"),
  "alt-hyp": () => altHyp("length"),
  "alt-hyp-pq": () => altHyp("pq"),
  "right-tri-trig": rightTriTrig,
  arc: arcFigure,
  "circle-tangent": circleTangent,
  "circle-in-square": circleInSquare,
  "rect-in-circle": rectInCircle,
};

export const figureIds = Object.keys(figures);
