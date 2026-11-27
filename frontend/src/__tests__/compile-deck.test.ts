import { describe, expect, it } from "vitest";
import { compile, load, DeckError, FIGURE_IDS } from "../../scripts/compile-deck.mjs";
import { resolve } from "node:path";

const topics = [{ id: "t", name: "Topic" }];
const card = (over: Record<string, unknown> = {}) => ({
  id: "c1", tier: "A", t: "Area", q: "Area of $x$", a: "$x^2$", x: ["$2x$", "$x$", "$x^3$"], ...over,
});
const deck = (cards: unknown[], notes: unknown[] = []) => ({ topics, cards: { t: cards }, notes });
const fails = (input: unknown, msg: RegExp) => {
  expect(() => compile(input)).toThrow(DeckError);
  expect(() => compile(input)).toThrow(msg);
};

describe("compile-deck", () => {
  it("compiles the real deck", () => {
    const root = resolve(process.cwd(), "..", "content");
    const d = compile(load(root));
    expect(d.cards).toHaveLength(169);
    expect(d.notes).toHaveLength(30);
    expect(d.topics).toHaveLength(9);
  });

  it("renders math and escapes text", () => {
    const d = compile(deck([card({ q: "a < b, $x$" })]));
    expect(d.cards[0].q).toContain("a &lt; b");
    expect(d.cards[0].q).toContain("katex");
    expect(d.cards[0].title).toBe("Area");
    expect(d.cards[0].qText).toBe("a < b, $x$");
  });

  it("1: rejects bad and repeated ids", () => {
    fails(deck([card({ id: "Bad Id" })]), /bad id/);
    fails(deck([card(), card()]), /used twice/);
  });

  it("2: rejects incomplete cards and answer clashes", () => {
    fails(deck([card({ q: "" })]), /q is empty/);
    fails(deck([card({ x: ["$1$", "$2$"] })]), /three wrong/);
    fails(deck([card({ x: ["$1$", "$ 1 $", "$2$"] })]), /repeated/);
    fails(deck([card({ x: ["$x ^2$", "$1$", "$2$"] })]), /also listed/);
  });

  it("3: rejects a bad tier, topic or figure", () => {
    fails(deck([card({ tier: "C" })]), /tier/);
    fails({ topics, cards: { nope: [card()] }, notes: [] }, /no such topic/);
    fails(deck([card({ fig: "nope" })]), /unknown figure/);
  });

  it("4: rejects unbalanced dollars and TeX KaTeX cannot render", () => {
    fails(deck([card({ a: "$x" })]), /unbalanced/);
    fails(deck([card({ a: "$\\frac{1}$" })]), /KaTeX/);
  });

  it("5: checks reverse families", () => {
    const f = (id: string, a: string, t: string) => card({ id, a, t, fam: "volume" });
    fails(deck([f("a", "$1$", "A"), f("b", "$7$", "B"), f("c", "$8$", "C")]), /at least four/);
    fails(deck([f("a", "$1$", "A"), f("b", "$1$", "B"), f("c", "$8$", "C"), f("d", "$9$", "D")]), /same answer/);
    fails(deck([f("a", "$1$", "A"), f("b", "$7$", "A"), f("c", "$8$", "C"), f("d", "$9$", "D")]), /same title/);
  });

  it("6: rejects a note that names a missing card", () => {
    fails(deck([card()], [{ id: "n1", topic: "t", title: "T", body: "B", for: ["nope"] }]), /not a card/);
  });

  it("7: rejects math in a card title", () => {
    fails(deck([card({ t: "Area of $x$" })]), /title must not contain math/);
    fails(deck([card({ t: undefined })]), /title must not contain math/);
  });

});
