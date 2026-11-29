import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import type { SessionView } from "../api";

const calls: [string, unknown[]][] = [];
vi.mock("../api", () => {
  const rec = (name: string) => (...args: unknown[]) => {
    calls.push([name, args]);
    return Promise.resolve(null);
  };
  return {
    api: { UpdateSettings: rec("UpdateSettings"), Answer: rec("Answer"), Confirm: rec("Confirm"), Undo: rec("Undo"), Move: rec("Move"), Tasks: rec("Tasks"), LeaveSession: rec("LeaveSession"), StartSession: rec("StartSession") },
    errMsg: String,
    on: () => () => {},
    initApi: async () => {},
  };
});
vi.mock("../diag", () => ({ box: () => "", reportOnce: () => {}, report: () => {} }));
vi.mock("../store", async () => {
  const { ref } = await import("vue");
  return { run: (p: Promise<unknown>) => p, view: ref("today"), snap: ref(null) };
});

import Study from "../views/Study.vue";

const chips = [1, 10, 1440, 4320, 10080, 43200].map((m) => ({ label: String(m), minutes: m }));
chips.push({ label: "Other", minutes: -1 });

function session(over: Partial<SessionView> = {}): SessionView {
  return {
    topicName: "Circles", index: 1, total: 3, rail: ["current", "ahead", "ahead"], canUndo: false, ended: null,
    item: { kind: "card", id: "circ", key: "circ#1", reverse: false, stem: "Q", formula: "", body: "", fig: "", options: ["a", "b", "c", "d"], sheet: false },
    feedback: null, chips, suggested: -1, ...over,
  } as SessionView;
}

const key = (k: string) => window.dispatchEvent(new KeyboardEvent("keydown", { key: k }));

describe("Study keys", () => {
  beforeEach(() => {
    calls.length = 0;
    vi.useFakeTimers({ toFake: ["performance"] });
  });
  afterEach(() => vi.useRealTimers());

  it("answers with 1–4 and ignores other numbers", async () => {
    const w = mount(Study, { props: { s: session() }, attachTo: document.body });
    key("7");
    key("3");
    await flushPromises();
    expect(calls).toEqual([["Answer", [2]]]);
    w.unmount();
  });

  it("holds keys for 250 ms after the verdict, then confirms the suggestion", async () => {
    const w = mount(Study, { props: { s: session() }, attachTo: document.body });
    await w.setProps({ s: session({ feedback: { chosen: 0, right: 0, correct: true, why: "", written: "", answer: "" }, suggested: 1, canUndo: true }) });
    await flushPromises();
    key("3"); // a doubled key press: ignored
    key("Enter");
    expect(calls).toEqual([]);
    vi.advanceTimersByTime(300);
    key("ArrowRight"); // 10 min → 1 day
    key("Enter");
    await flushPromises();
    expect(calls).toEqual([["Confirm", [1440]]]);
    key("z");
    await flushPromises();
    expect(calls.at(-1)).toEqual(["Undo", []]);
    w.unmount();
  });

  it("steps back and forward, and confirms an answer when stepping on", async () => {
    const w = mount(Study, { props: { s: session({ canBack: true, canForward: true }) }, attachTo: document.body });
    key("ArrowLeft");
    await flushPromises();
    key("ArrowRight");
    await flushPromises();
    expect(calls).toEqual([["Move", [-1]], ["Move", [1]]]);
    calls.length = 0;
    const cmd = (code: string) => window.dispatchEvent(new KeyboardEvent("keydown", { key: "[", code, metaKey: true }));
    cmd("BracketLeft");
    await flushPromises();
    await w.setProps({ s: session({ canBack: true, canForward: true, feedback: { chosen: 0, right: 0, correct: true, why: "", written: "", answer: "" }, suggested: 1 }) });
    vi.advanceTimersByTime(300);
    cmd("BracketRight");
    await flushPromises();
    expect(calls).toEqual([["Move", [-1]], ["Confirm", [10]]]);
    w.unmount();
  });

  it("only shows an item looked at again", async () => {
    const fb = { chosen: 0, right: 0, correct: true, why: "", written: "", answer: "" };
    const w = mount(Study, { props: { s: session({ review: true, minutes: 1440, chips: [], feedback: fb, canBack: false, canForward: true }) }, attachTo: document.body });
    expect(w.find(".dock").text()).toContain("It comes back in 1 day");
    key("2");
    key("ArrowLeft"); // there is nothing before it
    await flushPromises();
    expect(calls).toEqual([]);
    await w.find(".next").trigger("click");
    expect(calls).toEqual([["Move", [1]]]);
    w.unmount();
  });

  it("opens the tasks with T, and Esc closes them before it leaves", async () => {
    const s = session();
    s.item!.tasks = 3;
    const w = mount(Study, { props: { s }, attachTo: document.body });
    window.dispatchEvent(new KeyboardEvent("keydown", { key: "t", code: "KeyT" }));
    await flushPromises();
    expect(w.find(".panel-tasks").exists()).toBe(true);
    key("Escape");
    await flushPromises();
    expect(w.find(".panel-tasks").exists()).toBe(false);
    expect(calls.map((c) => c[0])).toEqual(["Tasks"]);
    key("Escape");
    await flushPromises();
    expect(calls.at(-1)).toEqual(["LeaveSession", []]);
    w.unmount();
  });

  it("selects a chip by number and reads Other", async () => {
    const w = mount(Study, { props: { s: session() }, attachTo: document.body });
    await w.setProps({ s: session({ feedback: { chosen: 1, right: 0, correct: false, why: "", written: "", answer: "" }, suggested: 0 }) });
    vi.advanceTimersByTime(300);
    key("5");
    key(" ");
    await flushPromises();
    expect(calls.at(-1)).toEqual(["Confirm", [10080]]);
    key("o");
    await flushPromises();
    const input = w.find("input");
    await input.setValue("3");
    await w.find("select").setValue("hours");
    await w.find("button.next").trigger("click");
    await flushPromises();
    expect(calls.at(-1)).toEqual(["Confirm", [180]]);
    w.unmount();
  });

  it("leaves with Escape", async () => {
    const w = mount(Study, { props: { s: session() }, attachTo: document.body });
    key("Escape");
    await flushPromises();
    expect(calls).toEqual([["LeaveSession", []]]);
    w.unmount();
  });

  it("counts right answers in a row, skipping notes", async () => {
    const rail = ["right", "wrong", "right", "read", "right", "current", "ahead"];
    const w = mount(Study, { props: { s: session({ rail }) }, attachTo: document.body });
    expect(w.find(".combo").text()).toBe("2 in a row");
    await w.setProps({ s: session({ rail: ["right", "wrong", "current"] }) });
    expect(w.find(".combo").exists()).toBe(false);
    w.unmount();
  });
});

describe("language switch in a session", () => {
  it("is in the top bar and keeps the focus where it was", async () => {
    const w = mount(Study, { props: { s: session() }, attachTo: document.body });
    const sw = w.findAll(".top .lang button");
    expect(sw.map((b) => b.text())).toEqual(["EN", "RU"]);
    const down = new MouseEvent("mousedown", { cancelable: true, bubbles: true });
    sw[1].element.dispatchEvent(down);
    expect(down.defaultPrevented).toBe(true);
    w.unmount();
  });
});
