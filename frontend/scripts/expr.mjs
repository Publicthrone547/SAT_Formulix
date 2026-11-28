// Formulas written as plain text ("4/3pir^3", "sqrt(r^2+h^2)", "1/2 b h"):
// a tokenizer, a parser with implicit multiplication, an evaluator, LaTeX
// output for the live preview, a converter from the deck's LaTeX answers,
// and a numeric equivalence test. Shared by the deck compiler (Node) and the
// window (Vite), so both read formulas the same way.

const WORDS = ["sqrt", "cbrt", "sin", "cos", "tan", "theta", "pi"];
const FUNCS = new Set(["sqrt", "cbrt", "sin", "cos", "tan"]);

export class ExprError extends Error {}

/** Normalizes typed symbols: π θ √ ² ³ · × − ° and decimal commas. */
export function normalize(s) {
  return String(s)
    .replace(/π/g, " pi ")
    .replace(/[θϑ]/g, " theta ")
    .replace(/√/g, " sqrt ")
    .replace(/²/g, "^2")
    .replace(/³/g, "^3")
    .replace(/[·×⋅∙]/g, "*")
    .replace(/[−–]/g, "-")
    .replace(/°/g, "")
    .replace(/(\d),(\d)/g, "$1.$2")
    .replace(/[[{]/g, "(")
    .replace(/[\]}]/g, ")");
}

export function tokenize(src) {
  const s = normalize(src);
  const out = [];
  let i = 0;
  while (i < s.length) {
    const ch = s[i];
    if (/\s/.test(ch)) {
      i++;
      continue;
    }
    const num = /^(\d+\.?\d*|\.\d+)/.exec(s.slice(i));
    if (num) {
      out.push({ k: "num", v: Number(num[1]) });
      i += num[1].length;
      continue;
    }
    if (/[A-Za-z]/.test(ch)) {
      // A run of letters splits into known words and single-letter variables.
      let j = i;
      while (j < s.length && /[A-Za-z]/.test(s[j])) {
        const w = WORDS.find((w) => s.startsWith(w, j));
        if (w) {
          out.push(FUNCS.has(w) ? { k: "fn", v: w } : w === "pi" ? { k: "pi" } : { k: "var", v: "theta" });
          j += w.length;
        } else {
          out.push({ k: "var", v: s[j] });
          j++;
        }
      }
      i = j;
      continue;
    }
    if ("+-*/^()".includes(ch)) {
      out.push({ k: ch });
      i++;
      continue;
    }
    throw new ExprError(`I cannot read "${ch}".`);
  }
  return out;
}

/** Parses plain text into a tree. Throws ExprError on a malformed formula. */
export function parse(src) {
  const t = tokenize(src);
  let p = 0;
  const peek = () => t[p];
  const take = (k) => (t[p] && t[p].k === k ? t[p++] : null);
  const startsAtom = (x) => x && (x.k === "num" || x.k === "var" || x.k === "pi" || x.k === "fn" || x.k === "(");

  function expr() {
    let a = term();
    for (;;) {
      if (take("+")) a = { t: "+", a, b: term() };
      else if (take("-")) a = { t: "-", a, b: term() };
      else return a;
    }
  }
  function term() {
    let a = unary();
    for (;;) {
      if (take("*")) a = { t: "*", a, b: unary() };
      else if (take("/")) a = { t: "/", a, b: unary() };
      else if (startsAtom(peek())) a = { t: "*", a, b: power() };
      else return a;
    }
  }
  function unary() {
    if (take("-")) return { t: "neg", a: unary() };
    if (take("+")) return unary();
    return power();
  }
  function power() {
    const base = atom();
    if (take("^")) return { t: "^", a: base, b: unary() };
    return base;
  }
  function atom() {
    const x = t[p++];
    if (!x) throw new ExprError("The formula ends too early.");
    switch (x.k) {
      case "num":
        return { t: "num", v: x.v };
      case "var":
        return { t: "var", v: x.v };
      case "pi":
        return { t: "pi" };
      case "fn":
        return { t: "fn", f: x.v, a: power() };
      case "(": {
        const e = expr();
        if (!take(")")) throw new ExprError("A bracket is not closed.");
        return { t: "()", a: e };
      }
    }
    throw new ExprError(`"${x.k}" is in the wrong place.`);
  }

  if (!t.length) throw new ExprError("Write a formula first.");
  const e = expr();
  if (p < t.length) throw new ExprError(t[p].k === ")" ? "There is a closing bracket too many." : "Part of the formula is left over.");
  return e;
}

/** The variables a formula uses, sorted. */
export function vars(ast, acc = new Set()) {
  if (!ast) return [];
  if (ast.t === "var") acc.add(ast.v);
  for (const k of ["a", "b"]) if (ast[k]) vars(ast[k], acc);
  return [...acc].sort();
}

export function evaluate(ast, env) {
  switch (ast.t) {
    case "num":
      return ast.v;
    case "pi":
      return Math.PI;
    case "var":
      if (!(ast.v in env)) return NaN;
      return env[ast.v];
    case "()":
      return evaluate(ast.a, env);
    case "neg":
      return -evaluate(ast.a, env);
    case "+":
      return evaluate(ast.a, env) + evaluate(ast.b, env);
    case "-":
      return evaluate(ast.a, env) - evaluate(ast.b, env);
    case "*":
      return evaluate(ast.a, env) * evaluate(ast.b, env);
    case "/":
      return evaluate(ast.a, env) / evaluate(ast.b, env);
    case "^":
      return Math.pow(evaluate(ast.a, env), evaluate(ast.b, env));
    case "fn": {
      const x = evaluate(ast.a, env);
      return { sqrt: Math.sqrt, cbrt: Math.cbrt, sin: Math.sin, cos: Math.cos, tan: Math.tan }[ast.f](x);
    }
  }
  return NaN;
}

const nameTex = (v) => (v === "theta" ? "\\theta" : v);

/** LaTeX for the live preview of what was typed. */
export function toTex(ast) {
  const wrap = (x) => `\\left(${toTex(x)}\\right)`;
  const sum = (x) => x.t === "+" || x.t === "-";
  switch (ast.t) {
    case "num":
      return String(ast.v);
    case "pi":
      return "\\pi ";
    case "var":
      return nameTex(ast.v) + " ";
    case "()":
      return ast.a.t === "/" ? toTex(ast.a) : wrap(ast.a);
    case "neg":
      return "-" + (sum(ast.a) ? wrap(ast.a) : toTex(ast.a));
    case "+":
      return `${toTex(ast.a)}+${toTex(ast.b)}`;
    case "-":
      return `${toTex(ast.a)}-${sum(ast.b) ? wrap(ast.b) : toTex(ast.b)}`;
    case "*": {
      const l = sum(ast.a) ? wrap(ast.a) : toTex(ast.a);
      const r = sum(ast.b) || ast.b.t === "neg" ? wrap(ast.b) : toTex(ast.b);
      const dot = /\d$/.test(l.trim()) && /^\d/.test(r) ? "\\cdot " : "";
      return l + dot + r;
    }
    case "/":
      return `\\dfrac{${toTex(ast.a.t === "()" ? ast.a.a : ast.a)}}{${toTex(ast.b.t === "()" ? ast.b.a : ast.b)}}`;
    case "^": {
      const b = ["num", "var", "pi"].includes(ast.a.t) || (ast.a.t === "()" && ast.a.a.t !== "/") ? toTex(ast.a) : wrap(ast.a);
      return `{${b}}^{${toTex(ast.b.t === "()" ? ast.b.a : ast.b)}}`;
    }
    case "fn":
      if (ast.f === "sqrt") return `\\sqrt{${toTex(ast.a.t === "()" ? ast.a.a : ast.a)}}`;
      if (ast.f === "cbrt") return `\\sqrt[3]{${toTex(ast.a.t === "()" ? ast.a.a : ast.a)}}`;
      return `\\${ast.f}${ast.a.t === "var" || ast.a.t === "num" ? " " + toTex(ast.a) : toTex(ast.a)}`;
  }
  return "";
}

/**
 * Converts a deck answer in LaTeX to plain text the parser reads, or returns
 * null when the answer is not a single expression (words, equations,
 * inequalities, pairs of coordinates).
 */
export function fromLatex(src) {
  if (/=|<|>|\\le(?![a-z])|\\ge(?![a-z])|\\text|\||_|\\%/.test(src)) return null;
  if (/,/.test(src.replace(/\\,/g, ""))) return null;
  let i = 0;
  function group() {
    // Reads {…} or a single character / command after ^ or a fraction.
    if (src[i] === "{") {
      i++;
      const s = seq("}");
      i++;
      return s;
    }
    if (src[i] === "\\") return command();
    return src[i++];
  }
  function command() {
    const m = /^\\([A-Za-z]+|.)/.exec(src.slice(i));
    i += m[0].length;
    const c = m[1];
    if (c === "frac" || c === "dfrac" || c === "tfrac") return ` ((${group()})/(${group()})) `;
    if (c === "sqrt") {
      if (src[i] === "[") {
        const j = src.indexOf("]", i);
        const n = src.slice(i + 1, j);
        i = j + 1;
        return n === "3" ? ` cbrt(${group()}) ` : ` ((${group()})^(1/${n})) `;
      }
      return ` sqrt(${group()}) `;
    }
    if (c === "pi") return " pi ";
    if (c === "theta") return " theta ";
    if (c === "sin" || c === "cos" || c === "tan") return ` ${c} `;
    if (c === "cdot" || c === "times") return " * ";
    if (c === "left" || c === "right") return "";
    if (c === "circ") return "";
    if (c === "," || c === ";" || c === "!" || c === " " || c === "quad") return " ";
    throw new ExprError(`unsupported command \\${c}`);
  }
  function seq(end) {
    let out = "";
    while (i < src.length && src[i] !== end) {
      const ch = src[i];
      if (ch === "\\") out += command();
      else if (ch === "{") out += `(${group()})`;
      else if (ch === "^") {
        i++;
        const g = group();
        out += g.trim() === "" ? "" : `^(${g})`;
      } else {
        out += ch;
        i++;
      }
    }
    return out;
  }
  try {
    const out = seq(undefined).replace(/\^\(\s*\)/g, "").replace(/\s+/g, " ").trim();
    parse(out);
    return out;
  } catch {
    return null;
  }
}

function seeded(seed) {
  let s = seed >>> 0;
  return () => {
    s = (s * 1664525 + 1013904223) >>> 0;
    return s / 2 ** 32;
  };
}

/**
 * Whether a typed formula equals the expected one: same variables, and the
 * same value at several random points.
 *   { ok: true } | { ok: false, reason: "parse" | "vars" | "value", message }
 */
export function check(typed, expected) {
  let a, b;
  try {
    b = parse(expected);
  } catch {
    return { ok: false, reason: "parse", message: "This card cannot be checked." };
  }
  try {
    a = parse(typed);
  } catch (e) {
    return { ok: false, reason: "parse", message: e.message };
  }
  const want = vars(b);
  const extra = vars(a).filter((v) => !want.includes(v));
  if (extra.length) {
    const show = (v) => (v === "theta" ? "θ" : v);
    return { ok: false, reason: "vars", message: `There is no ${extra.map(show).join(", ")} in this formula.` };
  }
  const rnd = seeded(20261128);
  let tried = 0;
  for (let k = 0; k < 24 && tried < 6; k++) {
    const env = {};
    for (const v of want) env[v] = v === "theta" ? 0.2 + rnd() * 1.1 : 1.2 + rnd() * 2.6;
    const x = evaluate(a, env);
    const y = evaluate(b, env);
    if (!Number.isFinite(y)) continue;
    tried++;
    if (!Number.isFinite(x) || Math.abs(x - y) > 1e-7 * Math.max(1, Math.abs(x), Math.abs(y))) {
      return { ok: false, reason: "value", message: "" };
    }
  }
  return tried ? { ok: true } : { ok: false, reason: "parse", message: "This card cannot be checked." };
}
