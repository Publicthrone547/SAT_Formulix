import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { compile, load } from "../../scripts/compile-deck.mjs";
import { check, evaluate, fromLatex, parse, toTex } from "../../scripts/expr.mjs";

const deck = JSON.parse(readFileSync(resolve(process.cwd(), "..", "internal", "deck", "deck.json"), "utf8"));
const card = (id: string) => deck.cards.find((c: { id: string }) => c.id === id);

describe("written formulas", () => {
  it("accepts the ways people type the same formula", () => {
    const sphere = card("vol-sphere").write;
    for (const t of ["4/3pir^3", "4/3*π*r³", "(4/3)πr^3", "4πr^3/3", "4/3 pi r^3", "4 pi r^3 / 3"]) {
      expect(check(t, sphere), t).toEqual({ ok: true });
    }
    expect(check("4/3pir^2", sphere).reason).toBe("value");
    expect(check("4/3pid^3", sphere).reason).toBe("vars");
    expect(check("4/3pir^", sphere).reason).toBe("parse");
  });

  it("checks formulas from across the deck", () => {
    const cases: [string, string[], string[]][] = [
      ["vol-cone", ["1/3pir^2h", "pir^2h/3", "(1/3)π r² h"], ["pir^2h", "1/3pir^2l"]],
      ["sa-cyl", ["2pir^2+2pirh", "2pir(r+h)"], ["pir^2+2pirh"]],
      ["area-tri", ["1/2bh", "bh/2", "0.5bh"], ["bh"]],
      ["arc-len", ["theta/360*2pir", "θ/180 pi r"], ["θ/360 pi r^2"]],
    ];
    for (const [id, good, bad] of cases) {
      const w = card(id).write;
      expect(w, id).toBeTruthy();
      for (const t of good) expect(check(t, w).ok, `${id}: ${t}`).toBe(true);
      for (const t of bad) expect(check(t, w).ok, `${id}: ${t}`).toBe(false);
    }
  });

  it("checks formulas beyond the deck: roots, angles, numbers", () => {
    const cases: [string, string[], string[]][] = [
      ["\\sqrt{h^2+\\left(\\dfrac{s}{2}\\right)^2}", ["sqrt(h^2+(s/2)^2)", "√(h²+s²/4)", "sqrt(h^2+s^2/4)"], ["sqrt(h^2+s^2)"]],
      ["\\dfrac{a}{\\sin\\theta}", ["a/sin(theta)", "a/sinθ"], ["a sinθ"]],
      ["x\\sqrt{3}", ["x sqrt(3)", "x√3", "sqrt3 x"], ["2x"]],
      ["180^\\circ", ["180", "180°"], ["360"]],
      ["\\dfrac{\\sqrt{3}}{2}", ["sqrt(3)/2", "√3/2"], ["1/2"]],
      ["\\sqrt[3]{r}", ["cbrt(r)", "r^(1/3)"], ["sqrt(r)"]],
      ["\\left(\\dfrac{D}{2}\\right)^2+\\left(\\dfrac{E}{2}\\right)^2-F", ["(D/2)^2+(E/2)^2-F", "D^2/4+E^2/4-F"], ["(D/2)^2+(E/2)^2+F"]],
    ];
    for (const [tex, good, bad] of cases) {
      const w = fromLatex(tex);
      expect(w, tex).toBeTruthy();
      for (const t of good) expect(check(t, w).ok, `${tex}: ${t}`).toBe(true);
      for (const t of bad) expect(check(t, w).ok, `${tex}: ${t}`).toBe(false);
    }
  });

  it("can check every writable card against itself", () => {
    const writable = deck.cards.filter((c: { write: string }) => c.write);
    expect(writable.length).toBe(61);
    for (const c of writable) expect(check(c.write, c.write).ok, c.id).toBe(true);
  });

  it("has no wrong answer that equals the right one", () => {
    const src = load(resolve(process.cwd(), "..", "content"));
    expect(compile(src).cards.length).toBe(deck.cards.length);
    for (const cards of Object.values(src.cards) as { id: string; x: string[] }[][]) {
      for (const c of cards) {
        for (const x of c.x) {
          const w = fromLatex(x.slice(1, -1));
          expect(w, `${c.id}: ${x}`).toBeTruthy();
          expect(check(w, card(c.id).write).ok, `${c.id}: ${x}`).toBe(false);
        }
      }
    }
  });

  it("gives the answers of real questions from the bank", () => {
    const n = (id: string, v: Record<string, number>) => evaluate(parse(card(id).write), v);
    const cases: [string, Record<string, number>, number][] = [
      ["perim-rect", { l: 3, w: 2 }, 10],
      ["perim-equi", { s: 27 }, 81],
      ["perim-equi-height", { h: 21 }, 42 * Math.sqrt(3)],
      ["area-para", { b: 52, h: 50 }, 2600],
      ["semi-area", { r: 26 }, 338 * Math.PI],
      ["area-rect-semi", { l: 20, w: 5 }, 100 + 50 * Math.PI],
      ["area-path", { l: 21, w: 13, x: 3 }, 240],
      ["vol-sq-prism", { s: 2, h: 16 }, 64],
      ["vol-sq-pyramid", { s: 39, h: 9 }, 4563],
      ["vol-cyl-d", { d: 14, h: 8 }, 392 * Math.PI],
      ["vol-cone-d", { d: 28, h: 6 }, 392 * Math.PI],
      ["vol-cube-sphere", { r: 41 }, 262672],
      ["lat-sq-prism", { s: 7, h: 11 }, 4 * 77],
      ["lat-sq-pyramid", { s: 192, l: 100 }, 75264 - 36864],
      ["sa-sq-pyramid-h", { s: 10, h: 11 }, 100 + 20 * Math.sqrt(146)],
      ["sa-rect-pyramid", { l: 18, w: 9, h: 12 }, 527.6881011236],
      ["sa-cyl-c", { C: 360, h: 36 }, 36 * 360 + 2 * Math.PI * (180 / Math.PI) ** 2],
      ["sa-cyl-sphere", { r: 22 }, 2904 * Math.PI],
      ["area-circle-in-square", { d: 176 }, 3872 * Math.PI],
    ];
    for (const [id, v, want] of cases) expect(Math.abs(n(id, v) - want), id).toBeLessThan(0.5);
    expect(2.6 * n("vol-sphere-d", { d: 31 })).toBeCloseTo(40556, -1);
    // Two equal prisms glued along their square bases lose those two bases.
    expect((2 * n("sa-sq-prism", { s: 8, h: 90 }) - 2 * 64) / n("sa-sq-prism", { s: 8, h: 90 })).toBeCloseTo(92 / 47, 9);
  });

  it("leaves out answers that are not one expression", () => {
    for (const s of ["(x-h)^2+(y-k)^2=r^2", "|a-b| < c < a+b", "(\\cos\\theta,\\ \\sin\\theta)", "\\dfrac{\\text{a}}{\\text{b}}", "m_1m_2=-1"]) {
      expect(fromLatex(s), s).toBeNull();
    }
  });

  it("previews what was typed", () => {
    expect(toTex(parse("4/3pir^3"))).toBe("\\dfrac{4}{3}\\pi {r }^{3}");
    expect(toTex(parse("sqrt(h^2+(s/2)^2)"))).toContain("\\sqrt{");
    expect(() => parse("(r+")).toThrow();
    expect(() => parse("r)")).toThrow();
  });
});
