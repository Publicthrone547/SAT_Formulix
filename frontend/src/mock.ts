// An in-memory fake of AppService for working on the interface in a browser
// (npm run dev:mock). It reads the compiled deck, so every screen shows real
// formulas, and it walks through fixed states chosen with ?state=:
//   first | today (default) | question | right | wrong | reverse | note | end
//   | write | write-right | write-wrong
// and ?view=library|settings for the other screens.
// The scheduling here is a simplified copy of the Go core; the Go tests are
// the reference.
import deckData from "../../internal/deck/deck.json";
import type {
  Chip, EndView, LibraryItem, SessionView, Settings, Snapshot, TopicView,
} from "../bindings/github.com/Publicthrone547/SAT_Formulix/internal/core/models.js";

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

const MIN = 60_000;
const STEPS = [1, 10, 1440, 4320, 10080, 43200];
type CS = { step: number; dueAt: number; intervalMin: number; seen: number; right: number; wrong: number; aside: boolean };
type Item = { kind: "card" | "note"; id: string };
type Q = { options: string[]; right: number; reverse: boolean };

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
    scope: string; name: string; kind: string; written: string; has: boolean; correct: boolean;
    queue: Item[]; current: Item | null; q: Q | null; chosen: number;
    results: string[]; answered: number; right: number; missed: string[]; shown: number; ended: boolean;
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

function advance() {
  const s = st.session!;
  s.current = null;
  s.q = null;
  s.chosen = -1;
  s.written = "";
  s.has = false;
  s.correct = false;
  if (!s.queue.length) {
    s.ended = true;
    return;
  }
  s.current = s.queue.shift()!;
  s.shown++;
  if (s.current.kind === "card" && s.kind !== "write") s.q = makeQuestion(cardById.get(s.current.id)!);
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
  const rail = [...s.results, ...(s.current ? ["current"] : []), ...s.queue.map(() => "ahead")];
  const v: SessionView = {
    topicName: s.name, kind: s.kind, index: s.results.length + 1, total: rail.length, rail, item: null, feedback: null,
    chips: [], suggested: -1, canUndo: !!s.undo, ended: null,
  };
  if (s.ended || !s.current) {
    const scheduled = [...st.cards.values()].filter((c) => c.dueAt > 0).map((c) => c.dueAt);
    const end: EndView = {
      answered: s.answered, right: s.right,
      missed: s.missed.map((id) => ({ title: cardById.get(id)!.title, answer: cardById.get(id)!.a })),
      nextDueAt: scheduled.length ? Math.min(...scheduled) : 0, moreNew: 15, canAhead: scheduled.length > 0,
    };
    v.ended = end;
    v.index = s.results.length;
    return v;
  }
  const it = s.current;
  if (it.kind === "note") {
    const n = noteById.get(it.id)!;
    v.item = { kind: "note", id: n.id, topic: n.topic, topicName: deck.topics.find((t) => t.id === n.topic)!.name, key: `${n.id}#${s.shown}`, reverse: false, stem: n.titleHtml, formula: "", body: n.body, fig: "", options: [], sheet: false, write: false, vars: [], expect: "" };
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
      sheet: c.sheet, write: true, vars: c.vars, expect: c.write,
    };
    if (s.has) {
      v.feedback = { chosen: -1, right: -1, correct: s.correct, why: c.why, written: s.written, answer: c.a };
      suggest(s.correct);
    }
    return v;
  }
  const q = s.q!;
  v.item = {
    kind: "card", id: c.id, topic: c.topic, topicName: deck.topics.find((t) => t.id === c.topic)!.name,
    key: `${c.id}#${s.shown}`, reverse: q.reverse,
    stem: q.reverse ? "What does this formula give?" : c.q, formula: q.reverse ? c.a : "", body: "",
    fig: q.reverse ? "" : c.fig, options: q.options, sheet: c.sheet, write: false, vars: [], expect: "",
  };
  v.chips = chips("card");
  if (s.chosen >= 0) {
    const correct = s.chosen === q.right;
    v.feedback = { chosen: s.chosen, right: q.right, correct, why: c.why, written: "", answer: c.a };
    const cs = st.cards.get(c.id);
    const m = !correct ? 1 : !cs || cs.seen === 0 ? 10 : STEPS[Math.min(cs.step + 1, 5)];
    v.suggested = v.chips.findIndex((x) => x.minutes === m);
  }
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
      kind, written: "", has: false, correct: false, queue, current: null, q: null,
      chosen: -1, results: [], answered: 0, right: 0, missed: [], shown: 0, ended: false, undo: null,
    };
    advance();
    return ok(snapshot());
  },
  Answer(option: number) {
    const s = st.session;
    if (s?.q && !s.has) Object.assign(s, { chosen: option, has: true, correct: option === s.q.right });
    return ok(snapshot());
  },
  AnswerWritten(text: string, correct: boolean) {
    const s = st.session;
    if (s && s.kind === "write" && !s.has) Object.assign(s, { written: text, has: true, correct });
    return ok(snapshot());
  },
  Confirm(minutes: number) {
    const s = st.session!;
    const it = s.current!;
    const { undo: _u, ...rest } = s;
    s.undo = { snapshot: JSON.stringify({ ...rest, chosen: -1, has: false, written: "", correct: false }), cards: JSON.stringify([...st.cards]) };
    if (it.kind === "card") {
      const correct = s.correct;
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
      s.results.push(correct ? "right" : "wrong");
      if (minutes <= 1) s.queue.splice(Math.min(3, s.queue.length), 0, it);
      else if (minutes <= 10) s.queue.push(it);
    } else {
      st.notes.set(it.id, { read: true, dueAt: minutes ? now() + minutes * MIN : 0 });
      s.results.push("read");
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
    const x = i + rnd() * 26 - 13;
    if (x < 30) set(c.id, { step: 4, intervalMin: 10080, seen: 5, right: 5, dueAt: now() + 5 * 86_400_000 });
    else if (x < 55) set(c.id, { step: 3, intervalMin: 4320, seen: 4, right: 4, dueAt: now() + 2 * 86_400_000 });
    else if (x < 78) set(c.id, { step: 2, intervalMin: 1440, dueAt: rnd() < 0.35 ? now() - (i + 1) * MIN : now() + 86_400_000 });
    else if (x < 100) set(c.id, { step: 1, intervalMin: 10, seen: 1, right: 1, dueAt: rnd() < 0.5 ? now() - (i + 1) * MIN : now() + 40 * MIN });
  });
  for (const id of ["slant-pyramid", "ceq-general-center", "cofn", "sim-parallel"]) {
    set(id, { wrong: 3, seen: 4, right: 1, step: 0, intervalMin: 10, dueAt: now() + 20 * MIN });
  }
  set(deck.cards[4].id, { aside: true });
  st.newToday = 7;
  st.notes.set("n-semicircle", { read: true, dueAt: 0 });
}

const state = params.get("state") ?? "today";
if (state !== "first") seed();
if (state === "nothing") {
  for (const cs of st.cards.values()) if (cs.dueAt <= now()) cs.dueAt = now() + 12 * MIN + 40_000;
  st.newToday = 15;
}
function startWith(ids: Item[], kind = "choose") {
  st.session = {
    scope: "", name: "Volume and surface area", kind, written: "", has: false, correct: false, queue: ids, current: null, q: null, chosen: -1, results: [],
    answered: 0, right: 0, missed: [], shown: 0, ended: false, undo: null,
  };
  advance();
}
const c = (id: string): Item => ({ kind: "card", id });
if (["question", "right", "wrong", "reverse", "end"].includes(state)) {
  if (state === "reverse") {
    forceReverse = true;
    st.cards.set("vol-cone", { step: 3, dueAt: now() - MIN, intervalMin: 4320, seen: 3, right: 3, wrong: 0, aside: false });
  }
  startWith([c("vol-cone"), c("slant-pyramid"), c("sa-cyl"), c("vol-sphere"), c("pyth"), c("ceq-standard")]);
  st.session!.results = ["right", "right", "wrong", "right", "read", "right"];
  if (state === "right") service.Answer(st.session!.q!.right);
  if (state === "wrong") service.Answer((st.session!.q!.right + 1) % 4);
  if (state === "end") {
    Object.assign(st.session!, { queue: [], current: null, ended: true, answered: 18, right: 15, missed: ["slant-pyramid", "ceq-general-center", "rect-pyramid-slant"] });
    st.session!.results = Array.from({ length: 18 }, (_, i) => ([3, 9, 14].includes(i) ? "wrong" : "right"));
  }
}
if (state === "note") startWith([{ kind: "note", id: "n-pyramid-triangle" }, c("slant-pyramid")]);
if (state === "write") startWith([c("vol-sphere"), c("slant-pyramid"), c("arc-len")], "write");
if (state === "write-right") {
  startWith([c("vol-sphere"), c("slant-pyramid")], "write");
  service.AnswerWritten("4/3pir^3", true);
}
if (state === "write-wrong") {
  startWith([c("slant-pyramid"), c("vol-sphere")], "write");
  service.AnswerWritten("sqrt(h^2+s^2)", false);
}
