import { describe, expect, it } from "vitest";
import { FIGURE_IDS } from "../../scripts/compile-deck.mjs";
import { figureIds, figures } from "../figures";

describe("figures", () => {
  it("draws exactly the figures the deck may name", () => {
    expect([...figureIds].sort()).toEqual([...FIGURE_IDS].sort());
  });

  it("stays inside the frame and marks what is asked with a ? or a green arc", () => {
    for (const id of figureIds) {
      const shapes = figures[id]();
      for (const s of shapes) {
        const nums = s.k === "path" ? s.d.match(/-?\d+(\.\d+)?/g)!.map(Number) : [s.at.x, s.at.y];
        for (const n of nums) expect(n, `${id}: ${n}`).toBeGreaterThan(-12);
        if (s.k === "label") {
          expect(s.at.x, id).toBeLessThan(212);
          expect(s.at.y, id).toBeLessThan(162);
        }
      }
      const asked = shapes.some((s) => s.ask);
      const noAsk = ["cylinder", "pipe", "cone-rh", "cone-rl", "pyramid-sh", "pyramid-sl", "rect-pyramid", "tri-parallel", "hourglass", "alt-hyp-pq", "right-tri-trig", "circle-tangent"];
      expect(asked, id).toBe(!noAsk.includes(id));
    }
  });
});
