import { describe, expect, it, vi } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { bodyHtml, compile, sourceName, spread } from "../../scripts/compile-tasks.mjs";
import { matches, readNumber, shownAnswer } from "../taskcheck";

const text = (v: string) => ({ t: "text", v });
const q = (key: string, over: object = {}) => ({
  question_key: key,
  passage: null,
  stem: { blocks: [{ type: "p", runs: [text("What is 1 < 2 & "), { t: "em", v: "x" }, { t: "sup", v: "2" }, text("?")] }] },
  choices: ["A", "B"].map((id) => ({ id, body: { blocks: [{ type: "p", runs: [text(id + "!")] }] } })),
  answer: { correct: { choice: "B" } },
  ...over,
});
const fig = (src: string) => `data:${src}`;

describe("compile-tasks", () => {
  it("renders runs, figures and tables, and escapes text", () => {
    const html = bodyHtml({ blocks: [
      { type: "p", align: "center", runs: [text("<b>"), { t: "math", v: "\\frac{1}{2}" }] },
      { type: "img", src: "/f.png", alt: 'a "q"', width: 10, height: 20 },
      { type: "table", header: [[], [text("H")]], rows: [[[text("1")], []]] },
    ] }, fig);
    expect(html).toContain('<p class="mid">&lt;b&gt;<span class="katex">');
    expect(html).toContain('<img src="data:/f.png" alt="a &quot;q&quot;" width="10" height="20">');
    expect(html).toContain("<th>H</th>");
    expect(() => bodyHtml({ blocks: [{ type: "video" }] }, fig)).toThrow(/unknown block/);
  });

  it("lists the tasks of a card once each and names what is wrong", () => {
    const bank = new Map([["k1", q("k1")], ["k2", q("k2")], ["k3", q("k3", { choices: [], answer: { correct: { values: ["7"] } } })], ["bad", q("bad", { answer: null })]]);
    const ids = new Set(["circ"]);
    const out = compile({ circ: ["k1", "k2", "k3"] }, bank, ids, fig);
    expect(out.cards.circ).toEqual(["k1", "k3"]); // k2 is k1 again
    expect(out.tasks.k1.html).toBe("<p>What is 1 &lt; 2 &amp; <em>x</em><sup>2</sup>?</p>");
    expect(out.tasks.k3.answers).toEqual(["7"]);
    expect(() => compile({ circ: ["nope"] }, bank, ids, fig)).toThrow(/no question nope/);
    expect(() => compile({ other: ["k1"] }, bank, ids, fig)).toThrow(/no such card/);
    expect(() => compile({ circ: ["bad"] }, bank, ids, fig)).toThrow(/bad: has no answer/);
  });

  it("takes kinds of task in turn", () => {
    const t = (id: string, html: string) => ({ id, html, source: "", choices: [], right: "", answers: [] });
    expect(spread([t("a", "cube of 3"), t("b", "cube of 4"), t("c", "a ball of 5")]).map((x) => x.id)).toEqual(["a", "c", "b"]);
  });

  it("names where a task is from", () => {
    expect(sourceName("dsat-2023-12-int-a:math-m1:05")).toBe("Dec 2023, Int A, M1 #5");
    expect(sourceName("2024-mar-int-c:math-m2:11")).toBe("Mar 2024, Int C, M2 #11");
    expect(sourceName("other")).toBe("");
  });
});

describe("typed answers", () => {
  it("reads numbers and fractions", () => {
    expect(["12", "0.75", ".75", "3/4", "1,500", "−2", "x", "1/0", ""].map(readNumber)).toEqual([12, 0.75, 0.75, 0.75, 1500, -2, null, null, null]);
  });
  it("accepts equal values and a full-length cut or rounding", () => {
    expect(matches("18.88", ["170/9"])).toBe(true);
    expect(matches("18.89", ["170/9"])).toBe(true);
    expect(matches("18.9", ["170/9"])).toBe(false);
    expect(matches("170/9", ["170/9"])).toBe(true);
    expect(matches("527.6", ["527.6881011236"])).toBe(true);
    expect(matches("528", ["527.6881011236"])).toBe(false);
    expect(matches("56.5", ["113/2", "56.5"])).toBe(true);
    expect(shownAnswer("527.6881011236")).toBe("≈ 527.6881");
    expect(shownAnswer("170/9")).toBe("170/9");
  });
});

vi.mock("../api", () => ({
  api: {
    Tasks: () => Promise.resolve([
      { id: "t1", source: "S", html: "<p>First</p>", choices: [{ id: "A", html: "1" }, { id: "B", html: "2" }], right: "B", answers: [] },
      { id: "t2", source: "S", html: "<p>Second</p>", choices: [], right: "", answers: ["7"] },
    ]),
  },
  errMsg: String, on: () => () => {}, initApi: async () => {},
}));
import TaskPanel from "../components/TaskPanel.vue";

describe("TaskPanel", () => {
  it("steps through the tasks, grades them and remembers", async () => {
    const w = mount(TaskPanel, { props: { card: "circ" } });
    await flushPromises();
    expect(w.text()).toContain("First");
    await w.findAll(".choice")[0].trigger("click");
    expect(w.find(".result").text()).toContain("Not quite.");
    expect(w.findAll(".choice")[1].classes()).toContain("right");
    const [back, next] = w.findAll(".ic");
    await next.trigger("click");
    expect(w.text()).toContain("Second");
    await w.find(".typed input").setValue("7.0");
    await w.find(".typed").trigger("submit");
    expect(w.find(".result").text()).toContain("Correct.");
    await back.trigger("click");
    expect(w.find(".result").text()).toContain("Not quite.");
    await w.find(".result .link").trigger("click");
    expect(w.findAll(".choice.right")).toHaveLength(0);
  });
});
