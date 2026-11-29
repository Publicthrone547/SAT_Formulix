// An in-memory fake of AppService for working on the interface in a browser
// (npm run dev:mock). It reads the compiled deck, so every screen shows real
// formulas, and it walks through fixed states chosen with ?state=:
//   first | today (default) | question | right | wrong | reverse | end (?card=id asks one card)
//   | write | write-right | write-wrong
// and ?view=library|settings for the other screens.
// The scheduling here is a simplified copy of the Go core; the Go tests are
// the reference.
import deckData from "../../internal/deck/deck.json";
import type {
  Chip, EndView, LibraryItem, SessionView, Settings, Snapshot, TopicView,
} from "../bindings/github.com/Publicthrone547/SAT_Formulix/internal/core/models.js";
import type { Task } from "../bindings/github.com/Publicthrone547/SAT_Formulix/internal/tasks/models.js";

type Card = {
  id: string; topic: string; tier: string; title: string; sheet: boolean; fam: string; fig: string;
  q: string; a: string; x: string[]; why: string; qText: string; write: string; vars: string[];
};
type Note = { id: string; topic: string; title: string; titleHtml: string; body: string; for: string[] };
const deck = deckData as unknown as { topics: { id: string; name: string }[]; cards: Card[]; notes: Note[] };

type Fn = (d: unknown) => void;
const listeners = new Map<string, Set<Fn>>();
export const bus = {
  on(name: string, cb: Fn): () => void {
    if (!listeners.has(name)) listeners.set(name, new Set());
    listeners.get(name)!.add(cb);
    return () => listeners.get(name)?.delete(cb);
  },
};

// The practice tasks: the owner's tasks.json when the dev server can read it
// (vite.config.ts), else two made-up ones.
type Book = { tasks: Record<string, Task>; cards: Record<string, string[]> };
const book: Book = await fetch("/mock-tasks.json")
  .then((r) => (r.ok ? (r.json() as Promise<Book>) : Promise.reject(new Error())))
  .catch(() => ({
    tasks: {
      s1: { id: "s1", source: "Sample", html: "<p>A cone has a radius of 3 and a height of 4. What is its volume?</p>", choices: ["4π", "12π", "36π", "48π"].map((x, i) => ({ id: "ABCD"[i], html: `<p>${x}</p>` })), right: "B", answers: [] },
      s2: { id: "s2", source: "Sample", html: "<p>A cone has a height of 10 and a volume of 30π. What is its radius?</p>", choices: [], right: "", answers: ["3"] },
    },
    cards: Object.fromEntries(deck.cards.map((x) => [x.id, ["s1", "s2"]])),
  }));

const MIN = 60_000;
const STEPS = [1, 10, 1440, 4320, 10080, 43200];
type CS = { step: number; dueAt: number; intervalMin: number; seen: number; right: number; wrong: number; aside: boolean };
type Item = { kind: "card" | "note"; id: string };
type Q = { options: string[]; right: number; reverse: boolean };
type Slot = { item: Item; q: Q | null; chosen: number; written: string; has: boolean; correct: boolean; done: boolean; minutes: number; shown: number };
const slot = (item: Item): Slot => ({ item, q: null, chosen: -1, written: "", has: false, correct: false, done: false, minutes: 0, shown: 0 });

const st = {
  cards: new Map<string, CS>(),
  notes: new Map<string, { read: boolean; dueAt: number }>(),
  newToday: 0,
  answeredNow: 0,
  rightNow: 0,
  settings: {
    newPerDay: 999, order: "shuffled", suggest: "steps", fixedMinutes: 1440, showNotes: true, reverse: true,
    includeLessCommon: true, skipSheet: false, remind: true, remindFrom: 540, remindUntil: 1320,
    remindEveryMin: 60, launchAtLogin: false, lang: new URLSearchParams(location.search).get("lang") === "ru" ? "ru" : "en",
  } as Settings,
  session: null as null | {
    scope: string; name: string; kind: string;
    slots: Slot[]; at: number; answered: number; right: number; missed: string[]; shown: number;
    undo: null | { snapshot: string; cards: string };
  },
};

const now = () => Date.now();
const cardById = new Map(deck.cards.map((c) => [c.id, c]));
const noteById = new Map(deck.notes.map((n) => [n.id, n]));
const shuffle = <T,>(a: T[]) => {
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
};
const escape = (s: string) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

function status(cs?: CS): string {
  if (cs?.aside) return "aside";
  if (!cs || cs.seen === 0) return "new";
  if (cs.intervalMin >= 10080) return "known";
  if (cs.wrong >= 2) return "trouble";
  return "learning";
}
function level(cs?: CS): number {
  if (!cs || cs.seen === 0) return 0;
  if (cs.intervalMin >= 10080) return 4;
  if (cs.intervalMin >= 4320) return 3;
  if (cs.intervalMin >= 1440) return 2;
  return 1;
}
const isDue = (cs?: CS) => !!cs && !cs.aside && cs.dueAt > 0 && cs.dueAt <= now();
const isNew = (cs?: CS) => !cs || (cs.seen === 0 && cs.dueAt === 0);
const eligible = (c: Card) => !st.cards.get(c.id)?.aside && (c.tier === "A" || st.settings.includeLessCommon) && !(c.sheet && st.settings.skipSheet);

function makeQuestion(c: Card): Q {
  const cs = st.cards.get(c.id);
  const fam = deck.cards.filter((o) => o.fam && o.fam === c.fam && o.id !== c.id && eligible(o));
  if (st.settings.reverse && c.fam && cs && cs.step >= 2 && fam.length >= 3 && (forceReverse || Math.random() < 0.3)) {
    forceReverse = false;
    const opts = [c.title, ...shuffle(fam).slice(0, 3).map((o) => o.title)].map(escape);
    const order = shuffle([0, 1, 2, 3]);
    return { options: order.map((i) => opts[i]), right: order.indexOf(0), reverse: true };
  }
  const opts = [c.a, ...shuffle([...c.x]).slice(0, 3)];
  const order = shuffle([0, 1, 2, 3]);
  return { options: order.map((i) => opts[i]), right: order.indexOf(0), reverse: false };
}
let forceReverse = false;

const cur = () => st.session!.slots[st.session!.at] as Slot | undefined;
function open(): number[] {
  const s = st.session!;
  const all = s.slots.map((x, i) => (x.done ? -1 : i)).filter((i) => i >= 0);
  return [...all.filter((i) => i > s.at), ...all.filter((i) => i < s.at)];
}
function show(i: number) {
  const s = st.session!;
  s.at = i;
  const x = cur();
  if (!x || x.shown) return;
  x.shown = ++s.shown;
  if (x.item.kind === "card" && s.kind !== "write") x.q = makeQuestion(cardById.get(x.item.id)!);
}
function advance() {
  show(open()[0] ?? st.session!.slots.length);
}
function ahead(): number {
  const s = st.session!;
  if (s.at + 1 < s.slots.length) return s.at + 1;
  if (s.at >= s.slots.length) return -1;
  return open()[0] ?? (s.slots.every((x) => x.done) ? s.slots.length : -1);
}

function chips(kind: string): Chip[] {
  if (kind === "note") {
    return [
      { label: "Don't repeat", minutes: 0 }, { label: "1 day", minutes: 1440 }, { label: "1 week", minutes: 10080 },
      { label: "1 month", minutes: 43200 }, { label: "Other", minutes: -1 },
    ];
  }
  const names = ["1 min", "10 min", "1 day", "3 days", "1 week", "1 month"];
  return [...STEPS.map((m, i) => ({ label: names[i], minutes: m })), { label: "Other", minutes: -1 }];
}

function sessionView(): SessionView | null {
  const s = st.session;
  if (!s) return null;
  const rail = s.slots.map((x, i) => (i === s.at ? "current" : !x.done ? "ahead" : x.item.kind === "note" ? "read" : x.correct ? "right" : "wrong"));
  const x = cur();
  const v: SessionView = {
    topicName: s.name, kind: s.kind, index: Math.min(s.at + 1, s.slots.length), total: s.slots.length, rail, item: null, feedback: null,
    chips: [], suggested: -1, canUndo: !!s.undo, ended: null,
    review: !!x?.done, minutes: x?.done ? x.minutes : 0, canBack: s.at > 0, canForward: ahead() >= 0, finished: s.slots.every((y) => y.done),
  };
  if (!x) {
    const scheduled = [...st.cards.values()].filter((c) => c.dueAt > 0).map((c) => c.dueAt);
    const end: EndView = {
      answered: s.answered, right: s.right,
      missed: s.missed.map((id) => ({ title: cardById.get(id)!.title, answer: cardById.get(id)!.a })),
      nextDueAt: scheduled.length ? Math.min(...scheduled) : 0, moreNew: 15, canAhead: scheduled.length > 0,
    };
    v.ended = end;
    return v;
  }
  const it = x.item;
  const taskCount = book.cards[it.id]?.length ?? 0;
  if (it.kind === "note") {
    const n = noteById.get(it.id)!;
    v.item = { kind: "note", id: n.id, topic: n.topic, topicName: deck.topics.find((t) => t.id === n.topic)!.name, key: `${n.id}#${s.shown}`, reverse: false, stem: n.titleHtml, formula: "", body: n.body, fig: "", options: [], sheet: false, write: false, vars: [], expect: "", tasks: 0 };
    v.chips = chips("note");
    v.suggested = 1;
    return v;
  }
  const c = cardById.get(it.id)!;
  v.chips = chips("card");
  const suggest = (correct: boolean) => {
    const cs = st.cards.get(c.id);
    const m = !correct ? 1 : !cs || cs.seen === 0 ? 10 : STEPS[Math.min(cs.step + 1, 5)];
    v.suggested = v.chips!.findIndex((x) => x.minutes === m);
  };
  if (s.kind === "write") {
    v.item = {
      kind: "card", id: c.id, topic: c.topic, topicName: deck.topics.find((t) => t.id === c.topic)!.name,
      key: `${c.id}#${s.shown}`, reverse: false, stem: c.q, formula: "", body: "", fig: c.fig, options: [],
      sheet: c.sheet, write: true, vars: c.vars, expect: c.write, tasks: taskCount,
    };
    if (x.has) {
      v.feedback = { chosen: -1, right: -1, correct: x.correct, why: c.why, written: x.written, answer: c.a };
      suggest(x.correct);
    }
    if (x.done) v.chips = [];
    return v;
  }
  const q = x.q!;
  v.item = {
    kind: "card", id: c.id, topic: c.topic, topicName: deck.topics.find((t) => t.id === c.topic)!.name,
    key: `${c.id}#${s.shown}`, reverse: q.reverse,
    stem: q.reverse ? "What does this formula give?" : c.q, formula: q.reverse ? c.a : "", body: "",
    fig: q.reverse ? "" : c.fig, options: q.options, sheet: c.sheet, write: false, vars: [], expect: "", tasks: taskCount,
  };
  if (x.has) {
    v.feedback = { chosen: x.chosen, right: q.right, correct: x.correct, why: c.why, written: "", answer: c.a };
    suggest(x.correct);
  }
  if (x.done) v.chips = [];
  return v;
}

function today() {
  const due = deck.cards.filter((c) => eligible(c) && isDue(st.cards.get(c.id))).length;
  const fresh = deck.cards.filter((c) => eligible(c) && isNew(st.cards.get(c.id))).length;
  const future = [...st.cards.values()].filter((c) => !c.aside && c.dueAt > now()).map((c) => c.dueAt);
  const topics: TopicView[] = deck.topics.map((t) => {
    const cs = deck.cards.filter((c) => c.topic === t.id);
    return {
      id: t.id, name: t.name,
      due: cs.filter((c) => eligible(c) && isDue(st.cards.get(c.id))).length,
      new: cs.filter((c) => eligible(c) && isNew(st.cards.get(c.id))).length,
      lit: cs.filter((c) => level(st.cards.get(c.id)) > 0).length,
      writable: cs.filter((c) => c.write && eligible(c)).length,
      writeDue: cs.filter((c) => c.write && eligible(c) && isDue(st.cards.get(c.id))).length,
      writeNew: cs.filter((c) => c.write && eligible(c) && isNew(st.cards.get(c.id))).length,
      bubbles: cs.map((c) => ({ id: c.id, title: c.title, status: status(st.cards.get(c.id)), level: level(st.cards.get(c.id)) })),
    };
  });
  return {
    due, newReady: Math.min(Math.max(0, st.settings.newPerDay - st.newToday), fresh), totalCards: deck.cards.length,
    nextDueAt: due === 0 && future.length ? Math.min(...future) : 0,
    firstRun: ![...st.cards.values()].some((c) => c.seen > 0),
    canAhead: [...st.cards.values()].some((c) => c.dueAt > 0 && !c.aside),
    writeTotal: deck.cards.filter((c) => c.write && eligible(c)).length,
    writeDue: deck.cards.filter((c) => c.write && eligible(c) && isDue(st.cards.get(c.id))).length,
    writeNew: deck.cards.filter((c) => c.write && eligible(c) && isNew(st.cards.get(c.id))).length,
    known: deck.cards.filter((c) => status(st.cards.get(c.id)) === "known").length,
    learning: deck.cards.filter((c) => status(st.cards.get(c.id)) === "learning").length,
    trouble: deck.cards.filter((c) => status(st.cards.get(c.id)) === "trouble").length,
    new: deck.cards.filter((c) => status(st.cards.get(c.id)) === "new").length,
    lit: deck.cards.filter((c) => level(st.cards.get(c.id)) > 0).length,
    streak: state === "first" ? 0 : 3,
    answeredToday: state === "first" ? 0 : 24 + st.answeredNow,
    rightToday: state === "first" ? 0 : 21 + st.rightNow,
    topics,
  };
}

function snapshot(): Snapshot {
  const t = today();
  return {
    now: now(), today: t, session: sessionView(), settings: { ...st.settings },
    system: { version: "1.0.0-mock", installed: false, dry: true, notifications: false, launchAtLogin: st.settings.launchAtLogin, dataDir: "~/Library/Application Support/Formulix" },
    tray: { text: t.due ? String(t.due) : "", glyph: t.due ? "filled" : "empty", status: "" },
    reminder: !st.settings.remind
      ? { status: "off", nextAt: 0, snoozedUntil: 0 }
      : snoozedUntil > now()
        ? { status: "snoozed", nextAt: 0, snoozedUntil }
        : { status: "scheduled", nextAt: now() + 47 * MIN, snoozedUntil: 0 },
    notice: params.get("notice") === "1" ? "Saved progress could not be read. A copy was kept." : "",
  };
}

let snoozedUntil = 0;
const ok = <T,>(v: T) => Promise.resolve(JSON.parse(JSON.stringify(v)) as T);

export const service = {
  Snapshot: () => ok(snapshot()),
  StartSession(scope: string, mode: string, kind = "choose") {
    const inScope = (c: Card) => (!scope || c.topic === scope) && (kind !== "write" || !!c.write);
    let queue: Item[];
    if (mode === "all") {
      queue = shuffle(deck.cards.filter((c) => inScope(c) && eligible(c)).map((c) => ({ kind: "card" as const, id: c.id })));
    } else if (mode === "ahead") {
      queue = deck.cards.filter((c) => inScope(c) && eligible(c) && (st.cards.get(c.id)?.dueAt ?? 0) > 0)
        .sort((a, b) => st.cards.get(a.id)!.dueAt - st.cards.get(b.id)!.dueAt).slice(0, 10)
        .map((c) => ({ kind: "card" as const, id: c.id }));
    } else {
      const due = shuffle(deck.cards.filter((c) => inScope(c) && eligible(c) && isDue(st.cards.get(c.id))));
      const allow = mode === "more" ? st.settings.newPerDay : Math.max(0, st.settings.newPerDay - st.newToday);
      const fresh = shuffle(deck.cards.filter((c) => inScope(c) && eligible(c) && isNew(st.cards.get(c.id)))).slice(0, allow);
      queue = [];
      let d = 0, n = 0;
      while (d < due.length || n < fresh.length) {
        for (let k = 0; k < 3 && d < due.length; k++) queue.push({ kind: "card", id: due[d++].id });
        if (n < fresh.length) {
          const c = fresh[n++];
          const note = kind !== "write" && st.settings.showNotes && deck.notes.find((x) => x.for.includes(c.id) && !st.notes.get(x.id)?.read);
          if (note && !queue.some((q) => q.id === note.id)) queue.push({ kind: "note", id: note.id });
          queue.push({ kind: "card", id: c.id });
        }
      }
    }
    if (!queue.length) return Promise.reject(new Error("nothing to study right now"));
    st.session = {
      scope, name: scope ? deck.topics.find((t) => t.id === scope)!.name : mode === "all" ? "Every formula" : "All topics",
      kind, slots: queue.map(slot), at: 0, answered: 0, right: 0, missed: [], shown: 0, undo: null,
    };
    show(0);
    return ok(snapshot());
  },
  Answer(option: number) {
    const x = cur();
    if (x?.q && !x.has) Object.assign(x, { chosen: option, has: true, correct: option === x.q.right });
    return ok(snapshot());
  },
  AnswerWritten(text: string, correct: boolean) {
    const x = cur();
    if (x && st.session!.kind === "write" && !x.has) Object.assign(x, { written: text, has: true, correct });
    return ok(snapshot());
  },
  Move(delta: number) {
    const to = delta < 0 ? st.session!.at - 1 : ahead();
    if (to >= 0) show(to);
    return ok(snapshot());
  },
  Tasks: (id: string) => ok((book.cards[id] ?? []).map((k) => book.tasks[k])),
  Confirm(minutes: number) {
    const s = st.session!;
    const x = cur()!;
    const it = x.item;
    const { undo: _u, ...rest } = s;
    const before = JSON.parse(JSON.stringify(rest));
    Object.assign(before.slots[s.at], { chosen: -1, has: false, written: "", correct: false });
    s.undo = { snapshot: JSON.stringify(before), cards: JSON.stringify([...st.cards]) };
    x.done = true;
    x.minutes = minutes;
    if (it.kind === "card") {
      const correct = x.correct;
      const cs = st.cards.get(it.id) ?? { step: -1, dueAt: 0, intervalMin: 0, seen: 0, right: 0, wrong: 0, aside: false };
      if (cs.seen === 0) st.newToday++;
      Object.assign(cs, {
        dueAt: now() + minutes * MIN, intervalMin: minutes, step: STEPS.reduce((a, m, i) => (minutes >= m ? i : a), 0),
        seen: cs.seen + 1, right: cs.right + (correct ? 1 : 0), wrong: cs.wrong + (correct ? 0 : 1),
      });
      st.cards.set(it.id, cs);
      s.answered++;
      st.answeredNow++;
      if (correct) st.rightNow++;
      if (correct) s.right++;
      else if (!s.missed.includes(it.id)) s.missed.push(it.id);
      if (minutes <= 1) s.slots.splice(Math.min(s.at + 4, s.slots.length), 0, slot(it));
      else if (minutes <= 10) s.slots.push(slot(it));
    } else {
      st.notes.set(it.id, { read: true, dueAt: minutes ? now() + minutes * MIN : 0 });
    }
    advance();
    return ok(snapshot());
  },
  Undo() {
    const s = st.session;
    if (s?.undo) {
      const restored = JSON.parse(s.undo.snapshot);
      st.cards = new Map(JSON.parse(s.undo.cards));
      st.session = { ...restored, undo: null };
    }
    return ok(snapshot());
  },
  LeaveSession() {
    st.session = null;
    return ok(snapshot());
  },
  Library(): Promise<LibraryItem[]> {
    const out: LibraryItem[] = [];
    for (const t of deck.topics) {
      for (const c of deck.cards.filter((c) => c.topic === t.id)) {
        const cs = st.cards.get(c.id);
        out.push({ kind: "card", id: c.id, topic: c.topic, title: c.title, tier: c.tier, status: status(cs), q: c.q, a: c.a, why: c.why, qText: c.qText, sheet: c.sheet, read: false, dueAt: cs?.dueAt ?? 0 });
      }
      for (const n of deck.notes.filter((n) => n.topic === t.id)) {
        const ns = st.notes.get(n.id);
        out.push({ kind: "note", id: n.id, topic: n.topic, title: n.title, tier: "", status: "note", q: "", a: n.body, why: "", qText: n.title, sheet: false, read: !!ns?.read, dueAt: ns?.dueAt ?? 0 });
      }
    }
    return ok(out);
  },
  Reschedule(id: string, minutes: number) {
    const cs = st.cards.get(id) ?? { step: -1, dueAt: 0, intervalMin: 0, seen: 0, right: 0, wrong: 0, aside: false };
    Object.assign(cs, { dueAt: now() + minutes * MIN, intervalMin: minutes });
    st.cards.set(id, cs);
    return ok(snapshot());
  },
  SetAside(id: string, aside: boolean) {
    const cs = st.cards.get(id) ?? { step: -1, dueAt: 0, intervalMin: 0, seen: 0, right: 0, wrong: 0, aside: false };
    cs.aside = aside;
    st.cards.set(id, cs);
    return ok(snapshot());
  },
  ResetCard(id: string) {
    st.cards.delete(id);
    st.notes.delete(id);
    return ok(snapshot());
  },
  UpdateSettings(s: Settings) {
    st.settings = { ...s };
    return ok(snapshot());
  },
  EraseAll(phrase: string) {
    if (phrase.trim() !== "ERASE") return Promise.reject(new Error("type ERASE to erase all progress"));
    st.cards.clear();
    st.notes.clear();
    st.newToday = 0;
    st.session = null;
    return ok(snapshot());
  },
  RequestNotifications: () => Promise.resolve(false),
  Snooze(minutes: number) {
    snoozedUntil = now() + minutes * MIN;
    return ok(snapshot());
  },
  Resume() {
    snoozedUntil = 0;
    return ok(snapshot());
  },
  TestReminder: () => Promise.resolve(),
  ClientLog: () => Promise.resolve(),
  OpenMain: () => Promise.resolve(),
  HidePopover: () => Promise.resolve(),
  Quit: () => Promise.resolve(),
  OpenDataFolder: () => Promise.resolve(),
};

// --- fixed states ----------------------------------------------------------

const params = typeof location !== "undefined" ? new URLSearchParams(location.search) : new URLSearchParams();

function seed() {
  const set = (id: string, cs: Partial<CS>) =>
    st.cards.set(id, { step: 2, dueAt: now() + 86_400_000, intervalMin: 1440, seen: 2, right: 2, wrong: 0, aside: false, ...cs });
  // A board part of the way there: the first topics are the furthest along.
  let r = 7;
  const rnd = () => ((r = (r * 1103515245 + 12345) >>> 0) / 2 ** 32);
  deck.cards.forEach((c, i) => {
    const x = i + rnd() * 8 - 4;
    if (x < 8) set(c.id, { step: 4, intervalMin: 10080, seen: 5, right: 5, dueAt: now() + 5 * 86_400_000 });
    else if (x < 14) set(c.id, { step: 3, intervalMin: 4320, seen: 4, right: 4, dueAt: now() + 2 * 86_400_000 });
    else if (x < 20) set(c.id, { step: 2, intervalMin: 1440, dueAt: rnd() < 0.35 ? now() - (i + 1) * MIN : now() + 86_400_000 });
    else if (x < 26) set(c.id, { step: 1, intervalMin: 10, seen: 1, right: 1, dueAt: rnd() < 0.5 ? now() - (i + 1) * MIN : now() + 40 * MIN });
  });
  for (const id of ["sa-sq-pyramid", "vol-pipe"]) {
    set(id, { wrong: 3, seen: 4, right: 1, step: 0, intervalMin: 10, dueAt: now() + 20 * MIN });
  }
  set(deck.cards[4].id, { aside: true });
  st.newToday = 7;
}

const state = params.get("state") ?? "today";
if (state !== "first") seed();
if (state === "nothing") {
  for (const cs of st.cards.values()) if (cs.dueAt <= now()) cs.dueAt = now() + 12 * MIN + 40_000;
  st.newToday = 15;
}
const c = (id: string): Item => ({ kind: "card", id });
function startWith(ids: Item[], kind = "choose") {
  st.session = {
    scope: "", name: "Volume and surface area", kind, slots: ids.map(slot), at: 0,
    answered: 0, right: 0, missed: [], shown: 0, undo: null,
  };
  show(0);
}
/** Puts answered cards before the current one. */
function answeredBefore(results: string[]) {
  const s = st.session!;
  const before = results.map((r, i): Slot => {
    const card = deck.cards[(i * 7) % deck.cards.length];
    const q = makeQuestion(card);
    const right = r === "right";
    return { ...slot(c(card.id)), q, has: true, correct: right, chosen: right ? q.right : (q.right + 1) % 4, done: true, minutes: right ? 1440 : 10, shown: ++s.shown };
  });
  s.slots.unshift(...before);
  s.at += before.length;
}
if (["question", "right", "wrong", "reverse", "end"].includes(state) && !params.get("card")) {
  if (state === "reverse") {
    forceReverse = true;
    st.cards.set("vol-cone", { step: 3, dueAt: now() - MIN, intervalMin: 4320, seen: 3, right: 3, wrong: 0, aside: false });
  }
  startWith([c("vol-cone"), c("sa-sq-pyramid"), c("sa-cyl"), c("vol-sphere"), c("circ"), c("area-circle")]);
  if (state === "end") {
    Object.assign(st.session!, { slots: [], at: 0, answered: 18, right: 15, missed: ["sa-sq-pyramid", "vol-pipe", "arc-len"] });
    answeredBefore(Array.from({ length: 18 }, (_, i) => ([3, 9, 14].includes(i) ? "wrong" : "right")));
  } else answeredBefore(["right", "right", "wrong", "right", "right"]);
  if (state === "right") service.Answer(cur()!.q!.right);
  if (state === "wrong") service.Answer((cur()!.q!.right + 1) % 4);
}
const only = params.get("card");
if (only) startWith([c(only)], state === "write" ? "write" : "choose");
else if (state === "write") startWith([c("vol-sphere"), c("sa-sq-pyramid"), c("arc-len")], "write");
if (state === "write-right") {
  startWith([c("vol-sphere"), c("sa-sq-pyramid")], "write");
  service.AnswerWritten("4/3pir^3", true);
}
if (state === "write-wrong") {
  startWith([c("sa-sq-pyramid"), c("vol-sphere")], "write");
  service.AnswerWritten("s^2+4sl", false);
}
