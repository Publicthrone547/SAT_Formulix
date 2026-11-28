// Compiles the deck: reads content/ (YAML), checks it, renders every math
// segment with KaTeX and writes internal/deck/deck.json, which the Go app
// embeds. Run with `npm run deck` (or `make deck` from the repository root).
import { readFileSync, readdirSync, writeFileSync, mkdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import YAML from "yaml";
import katex from "katex";
import { fromLatex, parse, vars as varsOf } from "./expr.mjs";

/** Every figure the app can draw (IMPLEMENTATION.md, appendix D). */
export const FIGURE_IDS = [
  "cylinder", "pipe", "cone-rh", "cone-rl", "cone-slant", "pyramid-sh", "pyramid-sl", "pyramid-slant",
  "rect-pyramid", "parallel-corr", "parallel-alt", "parallel-same", "tri-parallel", "hourglass",
  "tri-306090-hyp", "tri-306090-long", "tri-454590-hyp", "tri-454590-leg", "alt-hyp", "alt-hyp-pq",
  "right-tri-trig", "arc", "circle-tangent", "circle-in-square", "rect-in-circle",
];

const ID = /^[a-z0-9-]+$/;
const CARD_FIELDS = new Set(["id", "tier", "q", "a", "x", "why", "t", "sheet", "fam", "fig"]);

export class DeckError extends Error {}

const fail = (msg) => {
  throw new DeckError(msg);
};
const norm = (s) => String(s).replace(/\s+/g, "");
const escape = (s) =>
  s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#39;");

/** Renders text with $…$ math into HTML. Throws on unbalanced dollars or bad TeX. */
export function rich(src, where) {
  if (typeof src !== "string") fail(`${where}: expected text, got ${JSON.stringify(src)}`);
  const parts = src.split("$");
  if (parts.length % 2 === 0) fail(`${where}: unbalanced $ in ${JSON.stringify(src)}`);
  return parts
    .map((p, i) => {
      if (i % 2 === 0) return escape(p);
      try {
        return katex.renderToString(p, { throwOnError: true, displayMode: false });
      } catch (e) {
        fail(`${where}: KaTeX cannot render ${JSON.stringify(p)}: ${e.message}`);
      }
    })
    .join("");
}

/** Answers that read as a formula but are not one: YZ is a side, not Y·Z. */
const NOT_WRITABLE = new Set(["sim-order"]);

/**
 * A card can be asked as "write the formula" when its answer is one math
 * expression (no words, equations, inequalities or pairs). Returns the
 * plain-text form the checker reads and the variables it uses.
 */
export function writable(a) {
  const m = /^\$([^$]*)\$$/.exec(a.trim());
  const plain = m ? fromLatex(m[1]) : null;
  if (!plain) return { write: "", vars: [] };
  return { write: plain, vars: varsOf(parse(plain)) };
}

/** Strips the dollar signs, for plain-text titles of notes. */
const plain = (s) => s.replace(/\$/g, "");

/**
 * Checks and renders a deck given as data:
 *   { topics: [{id, name}], cards: { [topic]: card[] }, notes: note[] }
 * Returns the compiled deck or throws DeckError naming the card.
 */
export function compile(input) {
  const topics = input.topics ?? fail("topics: missing");
  const topicIds = new Set(topics.map((t) => t.id));
  const seen = new Set();
  const claim = (id, where) => {
    if (typeof id !== "string" || !ID.test(id)) fail(`${where}: bad id ${JSON.stringify(id)}`);
    if (seen.has(id)) fail(`${id}: id is used twice`);
    seen.add(id);
  };

  const cards = [];
  for (const t of topics) {
    for (const c of input.cards[t.id] ?? []) {
      claim(c.id, `${t.id} card`);
      for (const k of Object.keys(c)) if (!CARD_FIELDS.has(k)) fail(`${c.id}: unknown field ${k}`);
      if (!c.q || typeof c.q !== "string") fail(`${c.id}: q is empty`);
      if (!c.a || typeof c.a !== "string") fail(`${c.id}: a is empty`);
      if (!Array.isArray(c.x) || c.x.length < 3) fail(`${c.id}: needs at least three wrong answers in x`);
      const nx = c.x.map(norm);
      if (new Set(nx).size !== nx.length) fail(`${c.id}: a wrong answer is repeated in x`);
      if (nx.includes(norm(c.a))) fail(`${c.id}: the right answer is also listed in x`);
      if (c.tier !== "A" && c.tier !== "B") fail(`${c.id}: tier must be A or B`);
      if (c.fig !== undefined && !FIGURE_IDS.includes(c.fig)) fail(`${c.id}: unknown figure ${c.fig}`);
      const title = c.t ?? c.q;
      if (title.includes("$")) fail(`${c.id}: the title must not contain math; give the card a plain t`);
      cards.push({
        id: c.id,
        topic: t.id,
        tier: c.tier,
        title,
        sheet: c.sheet === true,
        fam: c.fam ?? "",
        fig: c.fig ?? "",
        q: rich(c.q, `${c.id}.q`),
        a: rich(c.a, `${c.id}.a`),
        x: c.x.map((s, i) => rich(s, `${c.id}.x[${i}]`)),
        why: c.why === undefined ? "" : rich(c.why, `${c.id}.why`),
        qText: c.q,
        ...(NOT_WRITABLE.has(c.id) ? { write: "", vars: [] } : writable(c.a)),
      });
    }
  }
  for (const k of Object.keys(input.cards)) if (!topicIds.has(k)) fail(`${k}: no such topic`);

  const fams = {};
  for (const c of cards) if (c.fam) (fams[c.fam] ||= []).push(c);
  for (const [f, m] of Object.entries(fams)) {
    if (m.length < 4) fail(`family ${f}: needs at least four cards, has ${m.length}`);
    if (new Set(m.map((c) => norm(c.a))).size !== m.length) fail(`family ${f}: two cards have the same answer`);
    if (new Set(m.map((c) => norm(c.title))).size !== m.length) fail(`family ${f}: two cards have the same title`);
  }

  const cardIds = new Set(cards.map((c) => c.id));
  const notes = [];
  for (const n of input.notes ?? []) {
    claim(n.id, "note");
    if (!topicIds.has(n.topic)) fail(`${n.id}: no such topic ${n.topic}`);
    for (const r of n.for ?? []) if (!cardIds.has(r)) fail(`${n.id}: for names ${r}, which is not a card`);
    notes.push({
      id: n.id,
      topic: n.topic,
      title: plain(n.title),
      titleHtml: rich(n.title, `${n.id}.title`),
      body: rich(n.body, `${n.id}.body`),
      for: n.for ?? [],
    });
  }

  return { topics: topics.map((t) => ({ id: t.id, name: t.name })), cards, notes };
}

/** Reads content/ from disk into the shape compile() takes. */
export function load(dir) {
  const topics = YAML.parse(readFileSync(join(dir, "topics.yaml"), "utf8"));
  const cards = {};
  for (const f of readdirSync(join(dir, "deck")).filter((f) => f.endsWith(".yaml")).sort()) {
    cards[f.replace(/\.yaml$/, "")] = YAML.parse(readFileSync(join(dir, "deck", f), "utf8")) ?? [];
  }
  const notes = YAML.parse(readFileSync(join(dir, "notes.yaml"), "utf8")) ?? [];
  return { topics, cards, notes };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
  const out = join(root, "internal", "deck", "deck.json");
  try {
    const deck = compile(load(join(root, "content")));
    mkdirSync(dirname(out), { recursive: true });
    writeFileSync(out, JSON.stringify(deck) + "\n");
    const per = (f) => deck.cards.reduce((o, c) => ((o[f(c)] = (o[f(c)] || 0) + 1), o), {});
    console.log(`${deck.cards.length} cards, ${deck.notes.length} notes, ${deck.cards.filter((c) => c.write).length} can be written`);
    console.log("per topic:", Object.entries(per((c) => c.topic)).map(([k, v]) => `${k} ${v}`).join(", "));
    console.log("per tier:", Object.entries(per((c) => c.tier)).map(([k, v]) => `${k} ${v}`).join(", "));
    console.log(`wrote ${out}`);
  } catch (e) {
    console.error(e instanceof DeckError ? `deck: ${e.message}` : e);
    process.exit(1);
  }
}
