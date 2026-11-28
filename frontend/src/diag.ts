// Lines from the window for the app's log: that a screen rendered and what
// it measured, and any error the window caught.
import { api, useMock } from "./api";

export function report(msg: string) {
  if (useMock) return;
  try {
    api.ClientLog(msg)?.catch?.(() => {});
  } catch {
    /* the log is best effort */
  }
}

const once = new Set<string>();
/** Reports a line the first time its key is seen in this launch. */
export function reportOnce(key: string, msg: () => string) {
  if (once.has(key)) return;
  once.add(key);
  window.setTimeout(() => report(msg()), 300);
}

/** The size of an element, for a log line. */
export function box(sel: string): string {
  const r = document.querySelector(sel)?.getBoundingClientRect();
  return r ? `${Math.round(r.width)}x${Math.round(r.height)}` : "missing";
}

export function installErrorReports() {
  window.addEventListener("error", (e) => report(`error ${e.message} at ${e.filename?.split("/").pop()}:${e.lineno}`));
  window.addEventListener("unhandledrejection", (e) => report(`rejection ${String((e as PromiseRejectionEvent).reason)}`));
}
