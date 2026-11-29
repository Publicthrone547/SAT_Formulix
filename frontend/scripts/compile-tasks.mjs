// Compiles the practice tasks: reads content/tasks.yaml (card id -> question
// keys) and the owner's local question bank, renders the tasks to HTML with
// their figures inline, and writes tasks.json into the app's data folder.
// Nothing from the bank goes into the repository or into the app itself.
// Run with `make tasks`. FORMULIX_BANK and FORMULIX_DATA override the paths.
import { existsSync, mkdirSync, readFileSync, readdirSync, renameSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, extname, join, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import YAML from "yaml";
import katex from "katex";

export class TaskError extends Error {}
const fail = (msg) => {
  throw new TaskError(msg);
};
const escape = (s) =>
  String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#39;");
const tex = (v, displayMode) => katex.renderToString(v, { throwOnError: true, displayMode });

/** The inline runs of a paragraph or a table cell. */
export function runsHtml(runs) {
  return (runs ?? [])
    .map((r) => {
      switch (r.t) {
        case "text": return escape(r.v);
        case "math": return tex(r.v, false);
        case "br": return "<br>";
        case "em": case "strong": case "sup": case "sub": case "u": return `<${r.t}>${escape(r.v)}</${r.t}>`;
        default: return fail(`unknown run ${JSON.stringify(r)}`);
      }
    })
    .join("");
}

/** A body ({ blocks: […] }) as HTML. figure(src) gives a data: address. */
export function bodyHtml(body, figure) {
  return (body?.blocks ?? [])
    .map((b) => {
      switch (b.type) {
        case "p": return `<p${b.align === "center" ? ' class="mid"' : ""}>${runsHtml(b.runs)}</p>`;
        case "math": return `<p class="mid">${tex(b.v, true)}</p>`;
        case "img": return `<img src="${escape(figure(b.src))}" alt="${escape(b.alt ?? "")}"${size(b)}>`;
        case "table": return tableHtml(b);
        default: return fail(`unknown block ${JSON.stringify(b.type)}`);
      }
    })
    .join("");
}

const size = (b) => (Number.isInteger(b.width) && Number.isInteger(b.height) ? ` width="${b.width}" height="${b.height}"` : "");

function tableHtml(b) {
  const row = (cells, tag) => `<tr>${cells.map((c) => `<${tag}>${runsHtml(c)}</${tag}>`).join("")}</tr>`;
  const cap = b.caption ? `<caption>${Array.isArray(b.caption) ? runsHtml(b.caption) : escape(b.caption)}</caption>` : "";
  const head = b.header ? `<thead>${row(b.header, "th")}</thead>` : "";
  return `<table>${cap}${head}<tbody>${b.rows.map((r) => row(r, "td")).join("")}</tbody></table>`;
}

/** "dsat-2023-12-int-a:math-m1:15" -> "Dec 2023, Int A, module 1, question 15". */
export function sourceName(key) {
  const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const m = /^(?:dsat-)?(\d{4})-(\d{2}|[a-z]{3})-([a-z]+)-([a-z])\w*:math-m(\d):0*(\d+)$/.exec(key);
  if (!m) return "";
  const month = /^\d/.test(m[2]) ? MONTHS[Number(m[2]) - 1] : m[2][0].toUpperCase() + m[2].slice(1);
  const form = m[3].length <= 2 ? m[3].toUpperCase() : m[3][0].toUpperCase() + m[3].slice(1);
  return `${month} ${m[1]}, ${form} ${m[4].toUpperCase()}, M${m[5]} #${m[6]}`;
}

/** One question of the bank as a task. */
export function compileTask(q, figure) {
  const correct = q.answer?.correct ?? fail("has no answer");
  const choices = (q.choices ?? []).map((c) => ({ id: c.id, html: bodyHtml(c.body, figure) }));
  const right = correct.choice ?? "";
  const answers = (correct.values ?? []).map(String);
  if (choices.length ? !choices.some((c) => c.id === right) : !answers.length) fail("has no usable answer");
  return {
    id: q.question_key,
    source: sourceName(q.question_key),
    html: bodyHtml(q.passage, figure) + bodyHtml(q.stem, figure),
    choices,
    right,
    answers,
  };
}

// Tasks that differ only in their numbers read as one kind; the list takes
// the kinds in turn, so that the first few tasks are not the same one.
const kindOf = (t) => t.html.replace(/<img[^>]*>/g, "").replace(/<[^>]*>/g, "").replace(/[\d.,/√π−+-]+/g, "#").replace(/\s+/g, " ").slice(0, 60);
export function spread(tasks) {
  const kinds = new Map();
  for (const t of tasks) {
    const k = kindOf(t);
    if (!kinds.has(k)) kinds.set(k, []);
    kinds.get(k).push(t);
  }
  const out = [];
  for (let i = 0; out.length < tasks.length; i++) for (const g of kinds.values()) if (g[i]) out.push(g[i]);
  return out;
}

// The same question printed in two forms is listed once.
export function unique(tasks) {
  const seen = new Set();
  return tasks.filter((t) => {
    const k = [t.html, ...t.choices.map((c) => c.html)].join("|").replace(/<(?!img)[^>]*>/g, "").replace(/\s+/g, "");
    return !seen.has(k) && seen.add(k);
  });
}

/** map: card id -> keys; questions: key -> question. */
export function compile(map, questions, cardIds, figure) {
  const tasks = {};
  const cards = {};
  for (const [card, keys] of Object.entries(map)) {
    if (!cardIds.has(card)) fail(`${card}: no such card`);
    if (new Set(keys).size !== keys.length) fail(`${card}: a task is listed twice`);
    const list = keys.map((k) => {
      const q = questions.get(k) ?? fail(`${card}: the bank has no question ${k}`);
      try {
        return (tasks[k] ??= compileTask(q, figure));
      } catch (e) {
        return fail(`${k}: ${e.message}`);
      }
    });
    cards[card] = spread(unique(list)).map((t) => t.id);
  }
  return { tasks, cards };
}

function readBank(dir) {
  const questions = new Map();
  for (const f of readdirSync(dir).filter((f) => f.endsWith(".json")).sort()) {
    for (const q of JSON.parse(readFileSync(join(dir, f), "utf8")).questions ?? []) questions.set(q.question_key, q);
  }
  return questions;
}

const MIME = { ".png": "image/png", ".webp": "image/webp", ".jpg": "image/jpeg", ".svg": "image/svg+xml" };
function figureReader(dir) {
  return (src) => {
    const file = resolve(dir, "." + src);
    const mime = MIME[extname(file)];
    if (!file.startsWith(resolve(dir) + sep) || !mime || !existsSync(file)) fail(`no figure ${src}`);
    return `data:${mime};base64,${readFileSync(file).toString("base64")}`;
  };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const root = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
  const bank = process.env.FORMULIX_BANK ?? join(homedir(), "projects", "gujurly_sat");
  const data = process.env.FORMULIX_DATA ?? join(homedir(), "Library", "Application Support", "Formulix");
  try {
    const map = YAML.parse(readFileSync(join(root, "content", "tasks.yaml"), "utf8"));
    const deck = JSON.parse(readFileSync(join(root, "internal", "deck", "deck.json"), "utf8"));
    const out = compile(
      map,
      readBank(join(bank, "backend", "content", "sat")),
      new Set(deck.cards.map((c) => c.id)),
      figureReader(join(bank, "frontend", "public")),
    );
    mkdirSync(data, { recursive: true });
    const file = join(data, "tasks.json");
    writeFileSync(file + ".tmp", JSON.stringify(out), { mode: 0o600 });
    renameSync(file + ".tmp", file);
    const none = deck.cards.filter((c) => !out.cards[c.id]?.length).map((c) => c.id);
    console.log(`${Object.keys(out.tasks).length} tasks for ${Object.keys(out.cards).length} of ${deck.cards.length} cards`);
    if (none.length) console.log("without tasks:", none.join(", "));
    console.log(`wrote ${file}`);
  } catch (e) {
    console.error(e instanceof TaskError ? `tasks: ${e.message}` : e);
    process.exit(1);
  }
}
